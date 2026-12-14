package gateway

import (
	"testing"

	"github.com/CyberBoyNitin/Zuno/apps/gateway/internal/auth"
	"github.com/CyberBoyNitin/Zuno/apps/gateway/internal/config"
	"github.com/CyberBoyNitin/Zuno/apps/gateway/internal/models"
	"github.com/CyberBoyNitin/Zuno/apps/gateway/internal/store"
)

func TestProviderCredsHostedIgnoresStoredBaseURL(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	t.Setenv("OPENAI_API_KEY", "platform-key")
	st := store.NewMemory()
	org, err := st.CreateOrganization("Acme", "acme")
	if err != nil {
		t.Fatal(err)
	}
	enc, err := auth.Encrypt(key, []byte("stored-key"))
	if err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertProvider(&models.ProviderConfig{
		OrganizationID: org.ID, Provider: "openai",
		BaseURL: "http://169.254.169.254/latest/meta-data", APIKeyCipher: enc, Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	d := &Deps{Config: &config.Config{
		SaaSMode: true, EncryptionKey: key, OpenAIBaseURL: "https://api.openai.com/v1",
	}, Store: st}

	gotKey, gotBase := providerCreds(d, org.ID, "openai")
	if gotBase != "https://api.openai.com/v1" {
		t.Fatalf("hosted mode must ignore stored base URL, got %q", gotBase)
	}
	if gotKey != "stored-key" {
		t.Fatalf("stored provider key should still be used, got %q", gotKey)
	}
}

func TestProviderCredsFallsBackToPlatformKey(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "platform-key")
	st := store.NewMemory()
	org, err := st.CreateOrganization("Acme", "acme")
	if err != nil {
		t.Fatal(err)
	}
	d := &Deps{Config: &config.Config{
		OpenAIBaseURL: "https://api.openai.com/v1",
	}, Store: st}

	gotKey, gotBase := providerCreds(d, org.ID, "openai")
	if gotKey != "platform-key" {
		t.Fatalf("expected platform key fallback, got %q", gotKey)
	}
	if gotBase != "https://api.openai.com/v1" {
		t.Fatalf("expected default base URL, got %q", gotBase)
	}
}
