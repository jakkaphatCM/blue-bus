package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"golang.org/x/term"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

func newCreateUserCmd() *cobra.Command { return newCreateUserCmdWith(runCreateUser) }

// newCreateUserCmdWith builds the command around run so tests can capture the input.
func newCreateUserCmdWith(run func(*cobra.Command, usecase.CreateUserInput) error) *cobra.Command {
	var role, email, name, preset string
	var passwordStdin bool

	cmd := &cobra.Command{
		Use:           "create-user",
		Short:         "Create a user account (admin, staff or customer)",
		SilenceUsage:  true,
		SilenceErrors: false,
		RunE: func(cmd *cobra.Command, args []string) error {
			password, err := readPassword(cmd, passwordStdin)
			if err != nil {
				return err
			}
			in := usecase.CreateUserInput{
				Name:     name,
				Email:    email,
				Password: password,
				Role:     enums.Role(role),
			}
			if cmd.Flags().Changed("preset") {
				p := enums.StaffPreset(preset)
				in.StaffPreset = &p
			}
			return run(cmd, in)
		},
	}
	cmd.Flags().StringVar(&role, "role", "", "customer, admin or staff")
	cmd.Flags().StringVar(&email, "email", "", "account email")
	cmd.Flags().StringVar(&name, "name", "", "display name")
	cmd.Flags().StringVar(&preset, "preset", "", "checker or supervisor (staff only, default checker)")
	cmd.Flags().BoolVar(&passwordStdin, "password-stdin", false, "read the password from one line of stdin")
	for _, f := range []string{"role", "email", "name"} {
		_ = cmd.MarkFlagRequired(f)
	}
	return cmd
}

func runCreateUser(cmd *cobra.Command, in usecase.CreateUserInput) error {
	var runErr error
	app := fx.New(
		fx.NopLogger,
		fx.WithLogger(func() fxevent.Logger { return fxevent.NopLogger }),
		coreProviders(),
		fx.Invoke(func(uc usecase.AuthUsecase) {
			u, err := uc.CreateUser(cmd.Context(), in)
			if err != nil {
				runErr = describeCreateUserError(err)
				return
			}
			fmt.Fprintf(cmd.OutOrStdout(), "created %s %s (%s)\n", u.Role, u.Email, u.PublicID)
		}),
	)
	if err := app.Err(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := app.Start(ctx); err != nil {
		return err
	}
	if err := app.Stop(ctx); err != nil && runErr == nil {
		runErr = err
	}
	return runErr
}

func describeCreateUserError(err error) error {
	var ae *apperror.AppError
	if !errors.As(err, &ae) {
		return err
	}
	var b strings.Builder
	b.WriteString(ae.Code)
	for _, f := range ae.Fields {
		fmt.Fprintf(&b, "\n  %s: %s", f.Field, f.Code)
	}
	return errors.New(b.String())
}

func readPassword(cmd *cobra.Command, fromStdin bool) (string, error) {
	if fromStdin {
		line, err := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
		if err != nil && !(errors.Is(err, io.EOF) && line != "") {
			return "", fmt.Errorf("read password from stdin: %w", err)
		}
		return strings.TrimRight(line, "\r\n"), nil
	}
	fd := int(os.Stdin.Fd())
	out := cmd.ErrOrStderr()
	fmt.Fprint(out, "Password: ")
	first, err := term.ReadPassword(fd)
	fmt.Fprintln(out)
	if err != nil {
		return "", fmt.Errorf("read password: %w", err)
	}
	fmt.Fprint(out, "Confirm password: ")
	second, err := term.ReadPassword(fd)
	fmt.Fprintln(out)
	if err != nil {
		return "", fmt.Errorf("read password: %w", err)
	}
	if string(first) != string(second) {
		return "", errors.New("passwords do not match")
	}
	return string(first), nil
}
