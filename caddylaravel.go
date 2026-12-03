package caddylaravel

import (
	"fmt"
	"net/http"
	"os"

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

func parseLaravel(
	h httpcaddyfile.Helper,
) (caddyhttp.MiddlewareHandler, error) {
	h.Next() // skip the "laravel" token

	if h.Next() {
		return nil, h.ArgErr()
	}

	return &Laravel{}, nil
}

type OptionsFactory func() laravel.Options

func SetOptionsFactory(factory OptionsFactory) {
	optionsFactory = factory
}

type Laravel struct {
	app *laravel.App
}

func (Laravel) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID: "http.handlers.laravel",
		New: func() caddy.Module {
			return &Laravel{}
		},
	}
}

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

func (l *Laravel) Cleanup() error {
	if l.app != nil {
		err := l.app.Close()
		if err != nil {
			return fmt.Errorf("unable to close handler: %w", err)
		}
	}

	return nil
}

func (l *Laravel) ServeHTTP(
	w http.ResponseWriter,
	r *http.Request,
	next caddyhttp.Handler,
) error {
	l.app.ServeHTTP(w, r)

	return nil
}
