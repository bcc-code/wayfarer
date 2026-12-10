package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func radius(points, full, zero int64, target, pin point) pinRow {
	return pinRow{Mode: "POINT_RADIUS", Points: points, Full: full, Zero: zero, Target: target, Pin: pin, W: 2000, H: 1400}
}

// The concave U of the load-test fixture (question 3)
var uShape = []point{{600, 300}, {1400, 300}, {1400, 1100}, {1200, 1100}, {1200, 500}, {800, 500}, {800, 1100}, {600, 1100}}

func TestExpectedPointsRadius(t *testing.T) {
	target := point{812, 430}
	cases := []struct {
		name string
		row  pinRow
		want int64
	}{
		{"on the target", radius(100, 40, 200, target, target), 100},
		{"exactly the full radius", radius(100, 40, 200, target, point{852, 430}), 100},
		// The notes' example: d = 40.45, 99.72 rounds up to the maximum
		{"just outside the full radius rounds up", radius(100, 40, 200, target, point{852, 436}), 100},
		{"linear in between", radius(100, 40, 200, target, point{932, 520}), 31}, // d = 150: 31.25
		{"exactly the zero radius", radius(100, 40, 200, target, point{932, 590}), 0},
		{"beyond the zero radius", radius(100, 40, 200, target, point{2000, 1400}), 0},
		{"full 0: plain linear falloff", radius(50, 0, 300, point{0, 0}, point{150, 0}), 25},
		// 5 * (10 - 9) / 2 = 2.5: half away from zero gives 3, half to even 2
		{"exact .5 rounds away from zero", radius(5, 8, 10, point{1000, 700}, point{991, 700}), 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, expectedPoints(tc.row))
		})
	}
	assert.True(t, isHalfCase(radius(5, 8, 10, point{1000, 700}, point{991, 700})))
	assert.False(t, isHalfCase(radius(100, 40, 200, target, point{932, 520})))
}

func TestInsidePolygon(t *testing.T) {
	cases := []struct {
		name string
		pin  point
		want bool
	}{
		{"inside the left arm", point{700, 800}, true},
		{"inside the top bar", point{1000, 400}, true},
		{"in the concave notch", point{1000, 600}, false},
		{"on the notch's top edge", point{1000, 500}, true},
		{"on a vertex", point{800, 1100}, true},
		{"on a reflex vertex", point{1200, 500}, true},
		{"one pixel outside a vertex", point{599, 300}, false},
		{"level with vertices, outside", point{1500, 500}, false},
		{"level with vertices, inside", point{1300, 500}, true},
		{"far outside", point{0, 0}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, inside(tc.pin, uShape))
		})
	}
}

const pinsHeader = "response_id,question_id,x,y,points_earned,map_scoring_mode,points,map_width,map_height,tx,ty,map_full_points_radius,map_zero_points_radius,polygon\n"

const uShapeCSV = `"{""(600,300)"",""(1400,300)"",""(1400,1100)"",""(1200,1100)"",""(1200,500)"",""(800,500)"",""(800,1100)"",""(600,1100)""}"`

func TestCheckPins(t *testing.T) {
	t.Run("all stored points match", func(t *testing.T) {
		in := pinsHeader +
			"r1,Q1,852,436,100,POINT_RADIUS,100,2000,1400,812,430,40,200,\n" +
			"r2,Q5,991,700,3,POINT_RADIUS,5,1000,700,1000,700,8,10,\n" +
			"r3,Q3,1000,500,100,POLYGON,100,2000,1400,,,,," + uShapeCSV + "\n" +
			"r4,Q3,1000,600,0,POLYGON,100,2000,1400,,,,," + uShapeCSV + "\n"
		var out bytes.Buffer
		ok, err := checkPins(strings.NewReader(in), &out)
		require.NoError(t, err)
		assert.True(t, ok, out.String())
		assert.Contains(t, out.String(), "pins=4 oracle_mismatch=0 invalid_stored=0 exact_half_cases=1")
	})

	t.Run("a wrong score fails", func(t *testing.T) {
		// Rounded half to even (2) instead of away from zero (3)
		in := pinsHeader + "r1,Q5,991,700,2,POINT_RADIUS,5,1000,700,1000,700,8,10,\n"
		var out bytes.Buffer
		ok, err := checkPins(strings.NewReader(in), &out)
		require.NoError(t, err)
		assert.False(t, ok)
		assert.Contains(t, out.String(), "MISMATCH r1 q=Q5 pin=(991,700) stored=2 expected=3")
	})

	t.Run("an unscored pin fails", func(t *testing.T) {
		in := pinsHeader + "r1,Q1,812,430,,POINT_RADIUS,100,2000,1400,812,430,40,200,\n"
		var out bytes.Buffer
		ok, err := checkPins(strings.NewReader(in), &out)
		require.NoError(t, err)
		assert.False(t, ok)
		assert.Contains(t, out.String(), "stored=NULL expected=100")
	})

	t.Run("pins that should never be stored fail", func(t *testing.T) {
		in := pinsHeader +
			"r1,Q1,812.5,430,100,POINT_RADIUS,100,2000,1400,812,430,40,200,\n" +
			"r2,Q1,2001,430,0,POINT_RADIUS,100,2000,1400,812,430,40,200,\n"
		var out bytes.Buffer
		ok, err := checkPins(strings.NewReader(in), &out)
		require.NoError(t, err)
		assert.False(t, ok)
		assert.Contains(t, out.String(), "invalid_stored=2")
	})
}
