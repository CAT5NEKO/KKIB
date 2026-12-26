package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"golang.org/x/term"

	cryptoadapter "kkib/backend/internal/adapter/crypto"
	postgresadapter "kkib/backend/internal/adapter/postgres"
	authapp "kkib/backend/internal/application/auth"
	ledgerapp "kkib/backend/internal/application/ledger"
	"kkib/backend/internal/config"
	"kkib/backend/internal/domain/auth"
	"kkib/backend/internal/domain/shared"
	"kkib/backend/internal/platform/clock"
	"kkib/backend/internal/platform/codes"
	"kkib/backend/internal/platform/password"
	"kkib/backend/internal/seed"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: household <migrate|admin create>")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "migrate":
		runMigrate(os.Args[2:])
	case "cleanup":
		runCleanup()
	case "admin":
		if len(os.Args) < 3 || os.Args[2] != "create" {
			fmt.Fprintln(os.Stderr, "usage: household admin create --email address")
			os.Exit(2)
		}
		runAdminCreate(os.Args[3:])
	case "seed-1999":
		runSeed1999(os.Args[2:])
	case "seed-bulk":
		runSeedBulk(os.Args[2:])
	case "invite":
		if len(os.Args) < 3 || os.Args[2] != "create" {
			fmt.Fprintln(os.Stderr, "usage: household invite create --created-by id [--email address] [--days 7] [--role user]")
			os.Exit(2)
		}
		runInviteCreate(os.Args[3:])
	default:
		fmt.Fprintln(os.Stderr, "unknown command")
		os.Exit(2)
	}
}

func runMigrate(args []string) {
	flags := flag.NewFlagSet("migrate", flag.ExitOnError)
	migrationsDir := flags.String("migrations", "migrations", "migrations directory")
	_ = flags.Parse(args)
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		fmt.Fprintln(os.Stderr, "DATABASE_URL is required")
		os.Exit(1)
	}
	if err := postgresadapter.Migrate(context.Background(), databaseURL, *migrationsDir); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("migrations applied")
}

func runCleanup() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ctx := context.Background()
	store, err := postgresadapter.NewStore(ctx, cfg.DatabaseURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer store.Close()
	if err := store.CleanupExpired(ctx, time.Now().UTC()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("expired auth data cleaned")
}

func runAdminCreate(args []string) {
	flags := flag.NewFlagSet("admin create", flag.ExitOnError)
	email := flags.String("email", "", "admin email")
	_ = flags.Parse(args)
	if strings.TrimSpace(*email) == "" {
		fmt.Fprintln(os.Stderr, "--email is required")
		os.Exit(1)
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		fmt.Fprintln(os.Stderr, "password input requires a terminal")
		os.Exit(1)
	}
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	passwordValue, err := readPassword("Password: ")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	confirm, err := readPassword("Confirm password: ")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if passwordValue != confirm {
		fmt.Fprintln(os.Stderr, "passwords do not match")
		os.Exit(1)
	}
	ctx := context.Background()
	store, err := postgresadapter.NewStore(ctx, cfg.DatabaseURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer store.Close()
	service := authapp.NewService(
		store,
		password.New(),
		codes.NewHasher([]byte(cfg.AuthPepper)),
		nil,
		clock.System{},
		codes.Generator{},
		cryptoadapter.ProofVerifier{},
		cfg.PublicOrigin,
	)
	user, recoveryCodes, err := service.CreateInitialAdmin(ctx, *email, passwordValue)
	if err != nil {
		if errors.Is(err, shared.ErrConflict) {
			fmt.Fprintln(os.Stderr, "admin already exists")
			os.Exit(1)
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("created admin: %s\n", user.Email)
	fmt.Println("recovery codes:")
	for _, code := range recoveryCodes {
		fmt.Println(code)
	}
}

func runInviteCreate(args []string) {
	flags := flag.NewFlagSet("invite create", flag.ExitOnError)
	email := flags.String("email", "", "invite email")
	days := flags.Int("days", 7, "expiry days")
	role := flags.String("role", "user", "role")
	createdBy := flags.String("created-by", "", "creator user id")
	_ = flags.Parse(args)
	if strings.TrimSpace(*createdBy) == "" {
		fmt.Fprintln(os.Stderr, "--created-by is required")
		os.Exit(1)
	}
	if *days <= 0 {
		fmt.Fprintln(os.Stderr, "--days must be positive")
		os.Exit(1)
	}
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ctx := context.Background()
	store, err := postgresadapter.NewStore(ctx, cfg.DatabaseURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer store.Close()
	service := authapp.NewService(
		store,
		password.New(),
		codes.NewHasher([]byte(cfg.AuthPepper)),
		nil,
		clock.System{},
		codes.Generator{},
		cryptoadapter.ProofVerifier{},
		cfg.PublicOrigin,
	)
	var emailPtr *string
	if trimmed := strings.TrimSpace(*email); trimmed != "" {
		emailPtr = &trimmed
	}
	code, invite, err := service.CreateInvite(ctx, *createdBy, emailPtr, auth.Role(*role), time.Now().UTC().Add(time.Duration(*days)*24*time.Hour))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("invite code: %s\n", code)
	fmt.Printf("expires at: %s\n", invite.ExpiresAt.Format(time.RFC3339))
}

func runSeed1999(args []string) {
	flags := flag.NewFlagSet("seed-1999", flag.ExitOnError)
	email := flags.String("email", "", "target user email")
	_ = flags.Parse(args)
	appEnv := os.Getenv("APP_ENV")
	if appEnv != "development" && appEnv != "test" {
		fmt.Fprintln(os.Stderr, "seed-1999 is only allowed in development or test")
		os.Exit(1)
	}
	if strings.TrimSpace(*email) == "" {
		fmt.Fprintln(os.Stderr, "--email is required")
		os.Exit(1)
	}
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ctx := context.Background()
	store, err := postgresadapter.NewStore(ctx, cfg.DatabaseURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer store.Close()
	user, err := store.GetUserByEmail(ctx, strings.ToLower(strings.TrimSpace(*email)))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ledger := ledgerapp.NewService(store, clock.System{})
	inserted, err := seed.Seed1999(ctx, user.ID, ledger)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if inserted == 0 {
		fmt.Println("1999 data already exists or nothing inserted")
		return
	}
	fmt.Printf("inserted %d entries for 1999\n", inserted)
}

func runSeedBulk(args []string) {
	flags := flag.NewFlagSet("seed-bulk", flag.ExitOnError)
	email := flags.String("email", "", "target user email")
	fromYear := flags.Int("from-year", 1999, "start year")
	toYear := flags.Int("to-year", 2026, "end year")
	perMonth := flags.Int("per-month", 30, "entries per month")
	seedValue := flags.Int64("seed", 19990101, "random seed")
	_ = flags.Parse(args)
	appEnv := os.Getenv("APP_ENV")
	if appEnv != "development" && appEnv != "test" {
		fmt.Fprintln(os.Stderr, "seed-bulk is only allowed in development or test")
		os.Exit(1)
	}
	if strings.TrimSpace(*email) == "" || *fromYear > *toYear || *perMonth < 0 {
		fmt.Fprintln(os.Stderr, "invalid arguments")
		os.Exit(1)
	}
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ctx := context.Background()
	store, err := postgresadapter.NewStore(ctx, cfg.DatabaseURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer store.Close()
	user, err := store.GetUserByEmail(ctx, strings.ToLower(strings.TrimSpace(*email)))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ledger := ledgerapp.NewService(store, clock.System{})
	inserted, err := seed.SeedBulk(ctx, user.ID, ledger, *fromYear, *toYear, *perMonth, *seedValue)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("inserted %d entries\n", inserted)
}

func readPassword(prompt string) (string, error) {
	fmt.Fprint(os.Stderr, prompt)
	value, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", err
	}
	return string(value), nil
}
