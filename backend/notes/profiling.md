# Performance Profiling Guide

How to find where the backend spends CPU and memory.

## Overview

The server serves no pprof endpoints (`net/http/pprof`): on the main router
they would be public. Profile from tests, with Linux `perf` on the box, or by
adding pprof to the loopback admin listener for a single run.

## Profiles from tests

For a resolver, loader or service a test or benchmark can drive (one package
per run):

```bash
go test -run '^$' -bench BenchmarkName -cpuprofile cpu.prof -memprofile mem.prof ./internal/loaders/
go test -run TestName -cpuprofile cpu.prof ./internal/graph/api/
```

## CPU profile of a running server (Linux)

The server is built with plain `go build`, so the binary keeps its symbols
and `perf` can sample it in place, e.g. on a load-test box
(`wayfarer@blue` / `wayfarer@green`):

```bash
sudo perf record -F 99 -g -p "$(systemctl show -p MainPID --value wayfarer@blue)" -- sleep 30
sudo perf report --no-children
```

## Heap and goroutine profiles of a running server

These need pprof. For a load-test run, register the handlers on the admin
listener (`ADMIN_ADDR`, bound to `127.0.0.1`, see `cmd/server/main.go`) in
the build you deploy, never on the main router:

```go
adminMux.HandleFunc("/debug/pprof/", pprof.Index) // serves heap, goroutine, allocs, ...
adminMux.HandleFunc("/debug/pprof/profile", pprof.Profile)
```

and read them on the box:

```bash
curl -s http://127.0.0.1:<admin-port>/debug/pprof/heap -o heap.prof
curl -s http://127.0.0.1:<admin-port>/debug/pprof/goroutine -o goroutine.prof
```

## Analyzing pprof profiles

```bash
go tool pprof -http=:8081 cpu.prof     # flame graph, top, call graph, source
go tool pprof -top cpu.prof
go tool pprof -list=FunctionName cpu.prof
go tool pprof -svg cpu.prof > cpu.svg
```

Look for:
- Functions with high "flat" time (time spent in the function itself)
- Functions with high "cum" time (time spent in function + callees)
- Unexpected allocations in hot paths
- Database query patterns (look for sqlc generated functions)

Common bottlenecks in this codebase:
- N+1 queries (check DataLoader usage)
- Missing database indices
- Inefficient GraphQL resolvers
- Large result sets loaded into memory
- Cache misses (`/metrics/cache`, loopback-only)

## Database Query Profiling

For SQL-specific profiling:

1. Enable PostgreSQL query logging:
   ```sql
   ALTER DATABASE wayfarer SET log_statement = 'all';
   ALTER DATABASE wayfarer SET log_duration = on;
   ALTER DATABASE wayfarer SET log_min_duration_statement = 100; -- log queries > 100ms
   ```

2. Check slow queries in logs:
   ```bash
   docker logs wayfarer-db 2>&1 | grep "duration:"
   ```

3. Use EXPLAIN ANALYZE in psql:
   ```sql
   EXPLAIN ANALYZE SELECT ...;
   ```

## Tips

- Profile during realistic load, not idle server
- CPU profiles need at least 10-30 seconds to be meaningful
- Compare profiles before and after optimization
- Focus on the hot path first (what's called most often)

## Troubleshooting

### "No samples" or empty profile
- Server needs to be under load while profiling
- Increase profiling duration
- Make sure you're hitting the slow code path

### Profile looks normal but still slow
- Check database query performance separately
- Look at network latency
- Check external API calls (Members API, Auth0)
- Review cache configuration

### High memory usage
- Compare heap and allocs profiles
- Look for leaked goroutines
- Check for large objects held in memory
- Review cache eviction policy
