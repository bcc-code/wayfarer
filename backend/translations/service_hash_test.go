package translations

import (
	"context"
	"net/http"
	"testing"

	"github.com/bcc-media/wayfarer/common"
	"github.com/stretchr/testify/assert"
)

type plainProvider struct{}

func (plainProvider) SendToTranslation(context.Context, string, []common.TranslationData) error {
	return nil
}

func (plainProvider) ProcessWebhook(context.Context, *http.Request, []byte) (*TranslatableCollection, []common.TranslationData, error) {
	return nil, nil, nil
}

type namespacedProvider struct {
	plainProvider
	ns string
}

func (p namespacedProvider) HashNamespace() string { return p.ns }

func TestService_HashKey(t *testing.T) {
	t.Run("plain provider keeps collection name", func(t *testing.T) {
		s := NewService(nil, plainProvider{})
		assert.Equal(t, "quizzes", s.hashKey(CollectionQuizzes))
	})

	t.Run("namespaced provider prefixes collection", func(t *testing.T) {
		s := NewService(nil, namespacedProvider{ns: "eztranslate"})
		assert.Equal(t, "eztranslate:quizzes", s.hashKey(CollectionQuizzes))
	})

	t.Run("empty namespace keeps collection name", func(t *testing.T) {
		s := NewService(nil, namespacedProvider{})
		assert.Equal(t, "consents", s.hashKey(CollectionConsents))
	})
}
