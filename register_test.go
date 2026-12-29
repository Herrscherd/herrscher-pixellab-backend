package pixellab

import (
	"errors"
	"io/fs"
	"slices"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/i18n"
	"github.com/Herrscherd/herrscher-contracts/i18n/i18ntest"
	"github.com/Herrscherd/herrscher-contracts/plugin"
)

func TestRegisterDeclaresABackend(t *testing.T) {
	var found *plugin.Plugin
	for _, declared := range plugin.Default.Backends() {
		if declared.Manifest.Kind == backendKind {
			found = &declared
		}
	}
	if found == nil {
		t.Fatalf("no backend registered under %s", backendKind)
	}
	if found.Manifest.Category != contracts.CategoryBackend || found.Backend == nil || found.Probe == nil || found.Catalog == nil {
		t.Fatalf("manifest %+v, want a backend factory, a probe and a catalog", found.Manifest)
	}
	if _, err := found.Backend(t.Context(), contracts.PluginConfig{Settings: map[string]string{settingAccounts: "", settingAsepriteDir: t.TempDir()}}); !errors.Is(err, ErrNoAccount) {
		t.Fatalf("factory without account error = %v, want ErrNoAccount", err)
	}
}

func TestCatalogRootListsTheLocales(t *testing.T) {
	entries, err := fs.ReadDir(localeRoot{}, ".")
	if err != nil {
		t.Fatalf("read the catalog root: %v", err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if !slices.Contains(names, "en.json") || !slices.Contains(names, "fr.json") {
		t.Fatalf("catalog root = %v, want en.json and fr.json", names)
	}
	if _, err := (localeRoot{}).Open("../go.mod"); !errors.Is(err, fs.ErrInvalid) {
		t.Fatalf("open outside the catalog error = %v, want fs.ErrInvalid", err)
	}
}

func TestProbeWithoutAccountNamesTheVariable(t *testing.T) {
	report := prober{}.probe(t.Context(), contracts.ProbeAccess{Config: contracts.PluginConfig{Settings: map[string]string{settingAsepriteDir: t.TempDir()}}})
	if report.State != contracts.HealthDown || report.Detail.Code != contracts.CodeHealthEnvMissing {
		t.Fatalf("probe = %+v, want down with the variable named", report)
	}
}

func TestProbeWithAccountIsConnected(t *testing.T) {
	cfg := contracts.PluginConfig{Settings: map[string]string{settingAccounts: "secret | 0.4.120", settingAsepriteDir: t.TempDir()}}
	if report := (prober{}).probe(t.Context(), contracts.ProbeAccess{Config: cfg}); report.State != contracts.HealthOK {
		t.Fatalf("probe = %+v, want ok", report)
	}
}

func TestSettingHelpsAreCatalogKeys(t *testing.T) {
	for _, setting := range settingDeclarations() {
		if setting.Help == "" || setting.Help == setting.Key {
			t.Errorf("setting %s has help %q, want a catalog key", setting.Key, setting.Help)
		}
	}
}

func TestEveryMessageRendersInEveryLanguage(t *testing.T) {
	sources, err := fs.Sub(localeFiles, "locales")
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := i18n.NewCatalog(nil, sources)
	if err != nil {
		t.Fatalf("NewCatalog: %v", err)
	}
	keys := []string{
		helpAccounts, helpAccountsFile, helpAsepriteDir, helpEndpoint,
		helpDefaultSize, helpMaxImages, helpTimeout, helpTurnTimeout, replyDelivered, progressPercent,
	}
	params := map[string]any{"Count": 2, "Percent": 40}
	for _, lang := range i18n.Languages() {
		for _, key := range keys {
			text, err := catalog.Message(lang, key, params)
			if err != nil || text == key {
				t.Errorf("%s %s = %q, %v", lang, key, text, err)
			}
		}
	}
}

func TestLocalesShareTheirKeys(t *testing.T) {
	ids := func(name string) []string {
		raw, err := localeFiles.ReadFile("locales/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return catalogIDs(t, raw)
	}
	if english, french := ids("en.json"), ids("fr.json"); !slices.Equal(english, french) {
		t.Fatalf("en %v and fr %v differ", english, french)
	}
}

func TestCatalogPassesTheHouseCheck(t *testing.T) {
	sources, err := fs.Sub(localeFiles, "locales")
	if err != nil {
		t.Fatal(err)
	}
	i18ntest.Check(t, sources)
}

func TestManifestDeclaresDisplayIdentity(t *testing.T) {
	for _, p := range plugin.Default.Backends() {
		if p.Manifest.Kind != "pixellab" {
			continue
		}
		if p.Manifest.DisplayName != "PixelLab" || p.Manifest.Logo != "pixellab" {
			t.Fatalf("display identity = %q/%q, want PixelLab/pixellab", p.Manifest.DisplayName, p.Manifest.Logo)
		}
		return
	}
	t.Fatal("pixellab did not self-register into plugin.Default")
}
