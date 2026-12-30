package caddylaravel

import (
	"fmt"
	"net/http"
	"os"
	"slices"
	"strings"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/httpcaddyfile"
	"github.com/caddyserver/caddy/v2/modules/caddyhttp"
	"github.com/spf13/cobra"

	caddycmd "github.com/caddyserver/caddy/v2/cmd"
	laravel "go.laravel.com"
)

var (
	optionsFactory OptionsFactory
	_              caddy.Module                = (*Laravel)(nil)
	_              caddy.Provisioner           = (*Laravel)(nil)
	_              caddy.CleanerUpper          = (*Laravel)(nil)
	_              caddyhttp.MiddlewareHandler = (*Laravel)(nil)
)

func init() {
	caddy.RegisterModule(Laravel{})

	httpcaddyfile.RegisterHandlerDirective("laravel", parseLaravel)

	httpcaddyfile.RegisterDirectiveOrder("laravel", httpcaddyfile.Before, "file_server")

	caddycmd.RegisterCommand(caddycmd.Command{
		Name:  "laravel",
		Usage: "[command] [arguments...]",
		Short: "Run Laravel Go console commands",
		CobraFunc: func(cmd *cobra.Command) {
			// Fall back to laravel when no Caddy command matches
			// Credits: https://github.com/henderkes/frankenphp/blob/56c8c992aa71311c49c4b2d87babff3807d17434/caddy/php-cli.go#L26-L30
			if len(os.Args) > 1 && !isCaddyCommand(os.Args[1:]) {
				os.Args = slices.Insert(os.Args, 1, cmd.Name())
			}

			cmd.DisableFlagParsing = true

			cmd.Args = cobra.ArbitraryArgs

			cmd.Run = func(cmd *cobra.Command, args []string) {
				if len(args) == 0 {
					args = []string{"list"}
				}

				originalArgs := os.Args
				defer func() {
					os.Args = originalArgs
				}()

				os.Args = append([]string{originalArgs[0]}, args...)

				laravel.Run(optionsFactory())
			}
		},
	})
}

// isCaddyCommand checks if the provided arguments correspond to a Caddy command.
// Credits: https://github.com/henderkes/frankenphp/blob/56c8c992aa71311c49c4b2d87babff3807d17434/caddy/php-cli.go#L38-L62
func isCaddyCommand(args []string) bool {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		// Cobra provides these outside Caddy's command registry.
		switch arg {
		case "help", cobra.ShellCompRequestCmd, cobra.ShellCompNoDescRequestCmd:
			return true
		case "--":
			return i == 0
		}
		if !strings.HasPrefix(arg, "-") {
			_, ok := caddycmd.Commands()[arg]
			return ok
		}
		flag, _, inline := strings.Cut(arg, "=")
		if i == 0 && (flag == "--help" || flag == "--version" || strings.Trim(flag[1:], "hv") == "") {
			return true
		}
		// Cobra accepts flags before a command. Skip their separate values.
		if !inline && (len(flag) == 2 || strings.HasPrefix(flag, "--")) {
			i++
		}
	}
	return false
}

// parseLaravel parses the Caddyfile directive for the Laravel handler and returns a new instance of the Laravel handler.
func parseLaravel(
	h httpcaddyfile.Helper,
) (caddyhttp.MiddlewareHandler, error) {
	h.Next() // skip the "laravel" token

	if h.Next() {
		return nil, h.ArgErr()
	}

	return &Laravel{}, nil
}

// OptionsFactory is a function type that returns laravel.Options for the Laravel handler.
type OptionsFactory func() laravel.Options

// SetOptionsFactory sets the factory function used to create laravel.Options for the Laravel handler.
func SetOptionsFactory(factory OptionsFactory) {
	optionsFactory = factory
}

// Laravel is a Caddy module that serves Laravel Go applications.
type Laravel struct {
	app *laravel.App
}

// CaddyModule returns the Caddy module information for the Laravel handler.
func (Laravel) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID: "http.handlers.laravel",
		New: func() caddy.Module {
			return &Laravel{}
		},
	}
}

// Provision provisions the Laravel handler by creating a new laravel.App instance.
func (l *Laravel) Provision(ctx caddy.Context) error {
	options := optionsFactory()
	options.Logger = ctx.Slogger()

	app, err := laravel.New(options)
	if err != nil {
		return fmt.Errorf("unable to provision handler: %w", err)
	}

	l.app = app

	return nil
}

// Cleanup cleans up resources used by the Laravel handler.
func (l *Laravel) Cleanup() error {
	if l.app != nil {
		err := l.app.Close()
		if err != nil {
			return fmt.Errorf("unable to close handler: %w", err)
		}
	}

	return nil
}

// ServeHTTP serves the Laravel Go application for incoming HTTP requests.
func (l *Laravel) ServeHTTP(
	w http.ResponseWriter,
	r *http.Request,
	next caddyhttp.Handler,
) error {
	l.app.ServeHTTP(w, r)

	return nil
}
