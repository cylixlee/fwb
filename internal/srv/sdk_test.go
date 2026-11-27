package srv

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
	"github.com/cylixlee/fwb/internal/srv/test"
)

var sdkWant = domain.FlutterVersion{Framework: "3.35.0", Channel: "stable", EngineRevision: "engine-1"}

// sdkFixture wires the real sdkProvider over the test ports.
type sdkFixture struct {
	cfg        *test.Config
	host       *test.Host
	store      *test.Store
	releases   *test.Releases
	downloader *test.Downloader
	rep        *test.Reporter
	provider   domain.SDKProvider
}

func newSDKFixture(kv ...string) *sdkFixture {
	f := &sdkFixture{
		cfg:        test.NewConfig(kv...),
		host:       test.NewHost(),
		store:      &test.Store{},
		releases:   &test.Releases{},
		downloader: &test.Downloader{},
		rep:        &test.Reporter{},
	}
	f.provider = NewSDKProvider(f.cfg, f.host, f.releases, f.downloader, f.store)
	return f
}

func (f *sdkFixture) ensure() (*domain.WindowsSDK, error) {
	return f.provider.Ensure(context.Background(), sdkWant, f.rep)
}

// freshSDK arranges a downloadable release that extracts into a new cache root.
func (f *sdkFixture) freshSDK(t *testing.T) *domain.WindowsSDK {
	t.Helper()
	f.store.RootDir = t.TempDir()
	f.host.ExtractCreatesBat = true
	f.store.Prepared = test.SDKIn(filepath.Join(f.store.RootDir, consts.SDKDirectoryName, "3.35.0-stable"))
	f.releases.Release = domain.WindowsSDKRelease{Archive: "flutter.zip"}
	return f.store.Prepared
}

func (f *sdkFixture) archive() string {
	return filepath.Join(f.store.RootDir, consts.SDKDownloadsDirectory, "flutter.zip")
}

func TestEnsureUsesOverrideSDK(t *testing.T) {
	root := test.WriteSDK(t, t.TempDir())
	for _, tc := range []struct{ name, override string }{
		{"wsl path", root},
		{"windows path", `C:\flutter`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newSDKFixture(consts.ConfigKeyWindowsFlutter, tc.override)
			f.host.ToWSLPath = root
			f.host.Reported = sdkWant
			got := test.Must(t, f.ensure)
			if got.Root != root || got.FlutterRoot != root {
				t.Fatalf("SDK = %+v, want root %s", got, root)
			}
			if f.host.VersionReads != 1 || f.store.Marked != 0 || len(f.downloader.URLs) != 0 {
				t.Errorf("the override was provisioned again (reads %d, marked %d)",
					f.host.VersionReads, f.store.Marked)
			}
		})
	}
}

func TestEnsureReturnsCachedSDK(t *testing.T) {
	cached := &domain.WindowsSDK{Root: "/cache", FlutterRoot: "/cache/flutter"}
	f := newSDKFixture()
	f.store.CachedSDK, f.store.Hit = cached, true

	if got := test.Must(t, f.ensure); got != cached {
		t.Fatalf("SDK = %+v, want the cached one", got)
	}
	if f.releases.Base != "" || len(f.downloader.URLs) != 0 {
		t.Errorf("cached SDK was fetched again")
	}
}

func TestEnsureDownloadsAndExtractsSDK(t *testing.T) {
	f := newSDKFixture(consts.ConfigKeyWindowsStorageURL, "https://mirror.example")
	prepared := f.freshSDK(t)
	f.store.Digest, f.releases.Release.SHA256 = "abc", "abc"

	if got := test.Must(t, f.ensure); got != prepared {
		t.Fatalf("SDK = %+v, want %+v", got, prepared)
	}
	wantURL := "https://mirror.example" + consts.ReleaseArchivePath + "flutter.zip"
	if len(f.downloader.URLs) != 1 || f.downloader.URLs[0] != wantURL {
		t.Fatalf("downloaded %v, want %s", f.downloader.URLs, wantURL)
	}
	if f.store.Sums != 1 || f.store.Marked != 1 {
		t.Errorf("checksum verified %d times, marked ready %d times", f.store.Sums, f.store.Marked)
	}
	for _, code := range []string{consts.EventSDKDownloading, consts.EventSDKExtracting, consts.EventSDKReady} {
		if !f.rep.Has(code) {
			t.Errorf("missing event %s in %v", code, f.rep.Events)
		}
	}
	if gauge := f.rep.LastGauge(); gauge == nil || !gauge.Finished || gauge.Aborted {
		t.Errorf("download meter = %+v, want done and not aborted", gauge)
	}
	if _, err := os.Stat(f.archive()); !os.IsNotExist(err) {
		t.Errorf("archive %s was not removed", f.archive())
	}
}

func TestEnsureResolvesStorageBase(t *testing.T) {
	for _, tc := range []struct{ name, cfg, env, want string }{
		{"configured", "https://mirror.example", "", "https://mirror.example"},
		{"environment", "", "https://env.example", "https://env.example"},
		{"default", "", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(consts.EnvFlutterStorageBaseURL, tc.env)
			f := newSDKFixture(consts.ConfigKeyWindowsStorageURL, tc.cfg)
			f.freshSDK(t)
			test.Must(t, f.ensure)
			if f.releases.Base != tc.want {
				t.Errorf("release index base = %q, want %q", f.releases.Base, tc.want)
			}
			if tc.want != "" {
				return
			}
			wantURL := consts.DefaultStorageBaseURL + consts.ReleaseArchivePath + "flutter.zip"
			if f.downloader.URLs[0] != wantURL {
				t.Errorf("downloaded %q, want %q", f.downloader.URLs[0], wantURL)
			}
		})
	}
}

func TestEnsurePropagatesFailures(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(*sdkFixture, *testing.T)
		code  consts.ErrorCode
		cause error
	}{
		{"override without flutter.bat", func(f *sdkFixture, _ *testing.T) {
			_ = f.cfg.Set(consts.ConfigKeyWindowsFlutter, "/missing")
		}, consts.ErrorCodeSDKOverride, nil},
		{"override engine mismatch", func(f *sdkFixture, t *testing.T) {
			_ = f.cfg.Set(consts.ConfigKeyWindowsFlutter, test.WriteSDK(t, t.TempDir()))
			f.host.Reported = domain.FlutterVersion{EngineRevision: "other"}
		}, consts.ErrorCodeFlutterOverride, nil},
		{"release index", func(f *sdkFixture, _ *testing.T) { f.releases.Err = test.ErrInjected }, "", test.ErrInjected},
		{"download", func(f *sdkFixture, t *testing.T) {
			f.freshSDK(t)
			f.downloader.Err = test.ErrInjected
		}, consts.ErrorCodeSDKDownload, test.ErrInjected},
		{"checksum", func(f *sdkFixture, t *testing.T) {
			f.freshSDK(t)
			f.releases.Release.SHA256, f.store.Digest = "published", "actual"
		}, consts.ErrorCodeSDKChecksum, nil},
		{"extract", func(f *sdkFixture, t *testing.T) {
			f.freshSDK(t)
			f.host.ExtractErr = test.ErrInjected
		}, consts.ErrorCodeSDKExtract, test.ErrInjected},
		{"missing flutter.bat", func(f *sdkFixture, t *testing.T) {
			f.freshSDK(t)
			f.host.ExtractCreatesBat = false
		}, consts.ErrorCodeSDKMissingBat, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newSDKFixture()
			tc.setup(f, t)

			_, err := f.ensure()
			if err == nil {
				t.Fatal("Ensure() succeeded, want error")
			}
			if tc.cause != nil && !errors.Is(err, tc.cause) {
				t.Errorf("error %v does not wrap the injected failure", err)
			}
			if tc.code != "" && test.CodeOf(t, err) != tc.code {
				t.Errorf("code = %s, want %s", test.CodeOf(t, err), tc.code)
			}
			if f.store.Marked != 0 {
				t.Errorf("SDK marked ready after a failure")
			}
		})
	}
}
