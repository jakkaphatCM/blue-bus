package config

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// testSecret is 32 bytes, the shortest accepted JWT_ACCESS_SECRET.
const testSecret = "0123456789abcdef0123456789abcdef"
const testTicketSecret = "fedcba9876543210fedcba9876543210"

// isolate runs the test from an empty directory (no .env) with the DB vars set
// and every auth var cleared.
func isolate(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	t.Setenv("DB_USERNAME", "u")
	t.Setenv("DB_PASSWORD", "p")
	t.Setenv("DB_NAME", "n")
	for _, k := range []string{
		"JWT_ACCESS_SECRET", "GOOGLE_CLIENT_ID", "ACCESS_TOKEN_TTL", "REFRESH_TOKEN_TTL",
		"SESSION_MAX_AGE", "PASSWORD_RESET_TTL", "PASSWORD_RESET_COOLDOWN", "APP_ENV", "SEAT_HOLD_TTL", "SEAT_HOLD_SWEEP_INTERVAL",
		"TICKET_QR_SECRET", "PAYMENT_CALLBACK_SECRET", "PAYMENT_CALLBACK_URL", "PAYMENT_CALLBACK_DELAY", "PAYMENT_CALLBACK_POLL_INTERVAL", "EMAIL_OUTBOX_POLL_INTERVAL",
		"STORAGE_ENDPOINT", "STORAGE_REGION", "STORAGE_BUCKET", "STORAGE_ACCESS_KEY", "STORAGE_SECRET_KEY",
		"STORAGE_PUBLIC_BASE_URL", "STORAGE_PATH_STYLE", "TRUSTED_PROXIES",
		"PAYMENT_GATEWAY", "OMISE_SECRET_KEY", "OMISE_API_BASE",
	} {
		t.Setenv(k, "")
	}
}

func TestLoad_RequiresJWTSecretAndGoogleClientID(t *testing.T) {
	isolate(t)
	_, err := Load()
	if err == nil {
		t.Fatal("expected error")
	}
	for _, name := range []string{"JWT_ACCESS_SECRET", "GOOGLE_CLIENT_ID"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error %q does not mention %s", err, name)
		}
	}
}

func TestLoad_AuthDefaults(t *testing.T) {
	isolate(t)
	t.Setenv("JWT_ACCESS_SECRET", testSecret)
	t.Setenv("GOOGLE_CLIENT_ID", "g")
	t.Setenv("PAYMENT_CALLBACK_SECRET", testSecret)
	t.Setenv("TICKET_QR_SECRET", testTicketSecret)
	setStorage(t)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	checks := []struct {
		name      string
		got, want time.Duration
	}{
		{"AccessTokenTTL", cfg.AccessTokenTTL, 24 * time.Hour},
		{"RefreshTokenTTL", cfg.RefreshTokenTTL, 168 * time.Hour},
		{"SessionMaxAge", cfg.SessionMaxAge, 720 * time.Hour},
		{"PasswordResetTTL", cfg.PasswordResetTTL, 30 * time.Minute},
		{"PasswordResetCooldown", cfg.PasswordResetCooldown, time.Minute},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
}

func TestLoad_ParsesDurations(t *testing.T) {
	isolate(t)
	t.Setenv("JWT_ACCESS_SECRET", testSecret)
	t.Setenv("GOOGLE_CLIENT_ID", "g")
	t.Setenv("PAYMENT_CALLBACK_SECRET", testSecret)
	t.Setenv("TICKET_QR_SECRET", testTicketSecret)
	setStorage(t)
	t.Setenv("ACCESS_TOKEN_TTL", "90m")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AccessTokenTTL != 90*time.Minute {
		t.Errorf("AccessTokenTTL = %v", cfg.AccessTokenTTL)
	}
}

// valid sets every required auth and storage variable to an accepted value.
func valid(t *testing.T) {
	t.Helper()
	isolate(t)
	t.Setenv("JWT_ACCESS_SECRET", testSecret)
	t.Setenv("GOOGLE_CLIENT_ID", "g")
	t.Setenv("PAYMENT_CALLBACK_SECRET", testSecret)
	t.Setenv("TICKET_QR_SECRET", testTicketSecret)
	setStorage(t)
}

// setStorage sets every required storage variable.
func setStorage(t *testing.T) {
	t.Helper()
	for k, v := range storageEnv {
		t.Setenv(k, v)
	}
}

var storageEnv = map[string]string{
	"STORAGE_ENDPOINT":        "http://localhost:9000",
	"STORAGE_BUCKET":          "bluebus",
	"STORAGE_ACCESS_KEY":      "ak",
	"STORAGE_SECRET_KEY":      "sk",
	"STORAGE_PUBLIC_BASE_URL": "http://localhost:9000/bluebus",
}

func TestLoad_RequiresStorage(t *testing.T) {
	for name := range storageEnv {
		t.Run(name, func(t *testing.T) {
			valid(t)
			t.Setenv(name, "")
			_, err := Load()
			if err == nil || !strings.Contains(err.Error(), "missing required env") || !strings.Contains(err.Error(), name) {
				t.Fatalf("err = %v, want missing required env naming %s", err, name)
			}
		})
	}
}

func TestLoad_StorageDefaults(t *testing.T) {
	valid(t)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	want := StorageConfig{
		Endpoint:      "http://localhost:9000",
		Region:        "us-east-1",
		Bucket:        "bluebus",
		AccessKey:     "ak",
		SecretKey:     "sk",
		PublicBaseURL: "http://localhost:9000/bluebus",
		PathStyle:     true,
	}
	if cfg.Storage != want {
		t.Errorf("Storage = %+v, want %+v", cfg.Storage, want)
	}
}

func TestLoad_StoragePathStyle(t *testing.T) {
	valid(t)
	t.Setenv("STORAGE_PATH_STYLE", "false")
	t.Setenv("STORAGE_REGION", "ap-southeast-1")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Storage.PathStyle || cfg.Storage.Region != "ap-southeast-1" {
		t.Errorf("Storage = %+v, want PathStyle false and region ap-southeast-1", cfg.Storage)
	}

	t.Setenv("STORAGE_PATH_STYLE", "sometimes")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "STORAGE_PATH_STYLE") {
		t.Fatalf("err = %v, want a STORAGE_PATH_STYLE error", err)
	}
}

func TestLoad_RejectsShortJWTSecret(t *testing.T) {
	valid(t)
	t.Setenv("JWT_ACCESS_SECRET", testSecret[:31])
	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "JWT_ACCESS_SECRET") {
		t.Fatalf("err = %v, want a JWT_ACCESS_SECRET length error", err)
	}
}

// The .env.example placeholder is refused in every environment (it is also
// shorter than the minimum), with a message that says how to fix it.
func TestLoad_RejectsPlaceholderJWTSecret(t *testing.T) {
	for _, appEnv := range []string{"development", "production"} {
		valid(t)
		t.Setenv("APP_ENV", appEnv)
		t.Setenv("JWT_ACCESS_SECRET", jwtSecretPlaceholder)
		_, err := Load()
		if err == nil || !strings.Contains(err.Error(), "placeholder") {
			t.Fatalf("%s: err = %v, want a placeholder error", appEnv, err)
		}
	}
}

func TestLoad_ProductionAcceptsRealSecret(t *testing.T) {
	valid(t)
	t.Setenv("APP_ENV", "production")
	if _, err := Load(); err != nil {
		t.Fatal(err)
	}
}

func TestLoad_RejectsInvalidDurations(t *testing.T) {
	for _, name := range []string{
		"ACCESS_TOKEN_TTL", "REFRESH_TOKEN_TTL", "SESSION_MAX_AGE",
		"PASSWORD_RESET_TTL", "PASSWORD_RESET_COOLDOWN",
	} {
		for _, v := range []string{"30", "soon", "0s", "-5m"} {
			t.Run(name+"="+v, func(t *testing.T) {
				valid(t)
				t.Setenv(name, v)
				_, err := Load()
				if err == nil || !strings.Contains(err.Error(), name) {
					t.Fatalf("err = %v, want an error naming %s", err, name)
				}
			})
		}
	}
}

func TestLoad_SeatHoldTTL(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    time.Duration
		wantErr bool
	}{
		{"unset", "", 10 * time.Minute, false},
		{"valid", "5m", 5 * time.Minute, false},
		{"too short", "30s", 0, true},
		{"too long", "16m", 0, true},
		{"not a duration", "abc", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolate(t)
			t.Setenv("JWT_ACCESS_SECRET", testSecret)
			t.Setenv("GOOGLE_CLIENT_ID", "g")
			t.Setenv("PAYMENT_CALLBACK_SECRET", testSecret)
			t.Setenv("TICKET_QR_SECRET", testTicketSecret)
			setStorage(t)
			t.Setenv("SEAT_HOLD_TTL", tt.value)
			cfg, err := Load()
			if tt.wantErr {
				if err == nil {
					t.Fatalf("SEAT_HOLD_TTL=%q: expected error", tt.value)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.SeatHoldTTL != tt.want {
				t.Errorf("SeatHoldTTL = %s, want %s", cfg.SeatHoldTTL, tt.want)
			}
		})
	}
}

func TestLoad_SeatHoldSweepInterval(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    time.Duration
		wantErr bool
	}{
		{"unset", "", 2 * time.Second, false},
		{"valid", "5s", 5 * time.Second, false},
		{"too short", "500ms", 0, true},
		{"too long", "2m", 0, true},
		{"not a duration", "x", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			valid(t)
			t.Setenv("SEAT_HOLD_SWEEP_INTERVAL", tt.value)
			cfg, err := Load()
			if tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), "SEAT_HOLD_SWEEP_INTERVAL") {
					t.Fatalf("SEAT_HOLD_SWEEP_INTERVAL=%q: err = %v, want an error naming SEAT_HOLD_SWEEP_INTERVAL", tt.value, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.SeatHoldSweepInterval != tt.want {
				t.Errorf("SeatHoldSweepInterval = %s, want %s", cfg.SeatHoldSweepInterval, tt.want)
			}
		})
	}
}

func TestLoad_PaymentCallbackSecret(t *testing.T) {
	tests := []struct {
		name  string
		value string
	}{
		{"missing", ""},
		{"placeholder", paymentSecretPlaceholder},
		{"31 bytes", testSecret[:31]},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			valid(t)
			t.Setenv("PAYMENT_CALLBACK_SECRET", tt.value)
			_, err := Load()
			if err == nil || !strings.Contains(err.Error(), "PAYMENT_CALLBACK_SECRET") {
				t.Fatalf("err = %v, want an error naming PAYMENT_CALLBACK_SECRET", err)
			}
		})
	}
}

func TestLoad_PaymentCallbackDefaults(t *testing.T) {
	valid(t)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.PaymentCallbackSecret != testSecret {
		t.Errorf("PaymentCallbackSecret = %q", cfg.PaymentCallbackSecret)
	}
	if cfg.PaymentCallbackURL != "http://localhost:8080/api/v1/payments/callback" {
		t.Errorf("PaymentCallbackURL = %q", cfg.PaymentCallbackURL)
	}
	if cfg.PaymentCallbackDelay != 2*time.Second {
		t.Errorf("PaymentCallbackDelay = %s", cfg.PaymentCallbackDelay)
	}
	if cfg.PaymentCallbackPollInterval != time.Second {
		t.Errorf("PaymentCallbackPollInterval = %s", cfg.PaymentCallbackPollInterval)
	}
}

func TestLoad_PaymentCallbackDelay(t *testing.T) {
	tests := []struct {
		value   string
		want    time.Duration
		wantErr bool
	}{
		{"0s", 0, false},
		{"30s", 30 * time.Second, false},
		{"31s", 0, true},
		{"-1s", 0, true},
		{"x", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			valid(t)
			t.Setenv("PAYMENT_CALLBACK_DELAY", tt.value)
			cfg, err := Load()
			if tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), "PAYMENT_CALLBACK_DELAY") {
					t.Fatalf("err = %v, want an error naming PAYMENT_CALLBACK_DELAY", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.PaymentCallbackDelay != tt.want {
				t.Errorf("PaymentCallbackDelay = %s, want %s", cfg.PaymentCallbackDelay, tt.want)
			}
		})
	}
}

func TestLoad_PaymentCallbackPollInterval(t *testing.T) {
	tests := []struct {
		value   string
		want    time.Duration
		wantErr bool
	}{
		{"200ms", 200 * time.Millisecond, false},
		{"10s", 10 * time.Second, false},
		{"100ms", 0, true},
		{"11s", 0, true},
		{"x", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			valid(t)
			t.Setenv("PAYMENT_CALLBACK_POLL_INTERVAL", tt.value)
			cfg, err := Load()
			if tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), "PAYMENT_CALLBACK_POLL_INTERVAL") {
					t.Fatalf("err = %v, want an error naming PAYMENT_CALLBACK_POLL_INTERVAL", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.PaymentCallbackPollInterval != tt.want {
				t.Errorf("PaymentCallbackPollInterval = %s, want %s", cfg.PaymentCallbackPollInterval, tt.want)
			}
		})
	}
}

func TestLoad_EmailOutboxPollInterval(t *testing.T) {
	tests := []struct {
		value   string
		want    time.Duration
		wantErr bool
	}{
		{"", 2 * time.Second, false},
		{"200ms", 200 * time.Millisecond, false},
		{"1m", time.Minute, false},
		{"100ms", 0, true},
		{"2m", 0, true},
		{"x", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			valid(t)
			if tt.value != "" {
				t.Setenv("EMAIL_OUTBOX_POLL_INTERVAL", tt.value)
			}
			cfg, err := Load()
			if tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), "EMAIL_OUTBOX_POLL_INTERVAL") {
					t.Fatalf("err = %v, want an error naming EMAIL_OUTBOX_POLL_INTERVAL", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.EmailOutboxPollInterval != tt.want {
				t.Errorf("EmailOutboxPollInterval = %s, want %s", cfg.EmailOutboxPollInterval, tt.want)
			}
		})
	}
}

func TestLoad_TicketQRSecret(t *testing.T) {
	tests := []struct {
		name  string
		value string
	}{
		{"missing", ""},
		{"placeholder", paymentSecretPlaceholder},
		{"31 bytes", testSecret[:31]},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			valid(t)
			t.Setenv("TICKET_QR_SECRET", tt.value)
			_, err := Load()
			if err == nil || !strings.Contains(err.Error(), "TICKET_QR_SECRET") {
				t.Fatalf("err = %v, want an error naming TICKET_QR_SECRET", err)
			}
		})
	}
}

func TestLoad_TicketQRSecretDiffersFromPaymentSecret(t *testing.T) {
	valid(t)
	t.Setenv("PAYMENT_CALLBACK_SECRET", testSecret)
	t.Setenv("TICKET_QR_SECRET", testSecret)
	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "TICKET_QR_SECRET") {
		t.Fatalf("err = %v, want an error naming TICKET_QR_SECRET", err)
	}
	if strings.Contains(err.Error(), testSecret) {
		t.Error("error leaks the secret value")
	}
}

// TRUSTED_PROXIES is empty by default (no proxy trusted) and takes a comma
// list of IPs and CIDRs; anything else stops startup.
func TestLoad_TrustedProxies(t *testing.T) {
	valid(t)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.TrustedProxies) != 0 {
		t.Errorf("default TrustedProxies = %v, want none", cfg.TrustedProxies)
	}

	t.Setenv("TRUSTED_PROXIES", "10.0.0.0/8, 192.0.2.1 ,::1")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"10.0.0.0/8", "192.0.2.1", "::1"}; !slices.Equal(cfg.TrustedProxies, want) {
		t.Errorf("TrustedProxies = %v, want %v", cfg.TrustedProxies, want)
	}

	for _, bad := range []string{"proxy.local", "10.0.0.0/33", "*"} {
		t.Setenv("TRUSTED_PROXIES", bad)
		if _, err := Load(); err == nil || !strings.Contains(err.Error(), "TRUSTED_PROXIES") {
			t.Errorf("%q: err = %v, want an error naming TRUSTED_PROXIES", bad, err)
		}
	}
}

func setBaseValid(t *testing.T) {
	t.Helper()
	isolate(t)
	t.Setenv("JWT_ACCESS_SECRET", testSecret)
	t.Setenv("GOOGLE_CLIENT_ID", "g")
	t.Setenv("PAYMENT_CALLBACK_SECRET", testSecret)
	t.Setenv("TICKET_QR_SECRET", testTicketSecret)
	setStorage(t)
}

func TestPaymentGateway_DefaultSimulator(t *testing.T) {
	setBaseValid(t)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.PaymentGateway != PaymentGatewaySimulator {
		t.Errorf("PaymentGateway = %q, want simulator", cfg.PaymentGateway)
	}
}

func TestPaymentGateway_Invalid(t *testing.T) {
	setBaseValid(t)
	t.Setenv("PAYMENT_GATEWAY", "stripe")
	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "PAYMENT_GATEWAY") {
		t.Fatalf("err = %v, want PAYMENT_GATEWAY error", err)
	}
}

func TestOmiseSecretKey_RequiredAndTestOnly(t *testing.T) {
	for _, key := range []string{"", "skey_live_x", "pkey_test_x"} {
		setBaseValid(t)
		t.Setenv("PAYMENT_GATEWAY", "omise")
		t.Setenv("OMISE_SECRET_KEY", key)
		_, err := Load()
		if err == nil || !strings.Contains(err.Error(), "OMISE_SECRET_KEY") {
			t.Errorf("key %q: err = %v, want OMISE_SECRET_KEY error", key, err)
		}
		if err != nil && key != "" && strings.Contains(err.Error(), key) {
			t.Errorf("error leaks the key value: %v", err)
		}
	}
	setBaseValid(t)
	t.Setenv("PAYMENT_GATEWAY", "omise")
	t.Setenv("OMISE_SECRET_KEY", "skey_test_abc")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.PaymentGateway != PaymentGatewayOmise || cfg.OmiseSecretKey != "skey_test_abc" {
		t.Errorf("got %q / key set=%v", cfg.PaymentGateway, cfg.OmiseSecretKey != "")
	}
}

func TestOmiseAPIBase_Default(t *testing.T) {
	setBaseValid(t)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.OmiseAPIBase != "https://api.omise.co" {
		t.Errorf("OmiseAPIBase = %q", cfg.OmiseAPIBase)
	}
}

// A key set under the simulator is checked like under omise (test keys only)
// and turns the Omise workers on; no key leaves them off.
func TestOmiseSecretKey_SimulatorMode(t *testing.T) {
	for _, key := range []string{"skey_live_x", "pkey_test_x"} {
		setBaseValid(t)
		t.Setenv("PAYMENT_GATEWAY", "simulator")
		t.Setenv("OMISE_SECRET_KEY", key)
		_, err := Load()
		if err == nil || !strings.Contains(err.Error(), "OMISE_SECRET_KEY") {
			t.Errorf("key %q: err = %v, want OMISE_SECRET_KEY error", key, err)
		}
		if err != nil && strings.Contains(err.Error(), key) {
			t.Errorf("error leaks the key value: %v", err)
		}
	}
	setBaseValid(t)
	t.Setenv("OMISE_SECRET_KEY", "skey_test_abc")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Gateway() != enums.PaymentGatewaySimulator || !cfg.OmiseEnabled() {
		t.Errorf("gateway %s omise enabled %v, want simulator with omise enabled", cfg.Gateway(), cfg.OmiseEnabled())
	}
	setBaseValid(t)
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.OmiseEnabled() {
		t.Error("omise enabled without a key")
	}
}
