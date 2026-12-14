package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/repository/postgres"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	email := flag.String("email", "", "Google account email to allow")
	admin := flag.Bool("admin", false, "Grant admin access")

	flag.Parse()

	if *email == "" {
		flag.Usage()

		return errors.New("email is required")
	}

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}

	defer pool.Close()

	users := postgres.NewUserRepository(pool)

	user, err := users.Upsert(ctx, *email)
	if err != nil {
		return fmt.Errorf("upsert user: %w", err)
	}

	if !*admin {
		fmt.Printf("allowed %s\n", user.Email)

		return nil
	}

	if _, err := users.Update(ctx, user.ID, domain.UserUpdate{Email: user.Email, IsAdmin: true}); err != nil {
		return fmt.Errorf("grant admin: %w", err)
	}

	fmt.Printf("allowed %s as an admin\n", user.Email)

	return nil
}
