# caddy-laravel

A Caddy HTTP handler for serving Laravel Go applications.

## Requirements

- Go 1.27 or later
- Laravel Go 0.x

## Usage

Start with a Laravel Go application. Install the [Laravel CLI](https://github.com/laravel/go) if needed, then create your application:

```sh
laravel new example-app --go
cd example-app
```

### Update `main.go`

Replace the Laravel `laravel.Run(bootstrap.Options())` entry point with:

```go
package main

import (
	_ "time/tzdata"

	caddycmd "github.com/caddyserver/caddy/v2/cmd"
	caddylaravel "github.com/devhammed/caddy-laravel"

	_ "github.com/caddyserver/caddy/v2/modules/standard"

	"app/bootstrap"
)

func main() {
	caddylaravel.SetOptionsFactory(bootstrap.Options)

	caddycmd.Main()
}
```

### Create `Caddyfile`

Create a file named `Caddyfile` in the project root:

```caddyfile
localhost:8000 {
    root * public

    laravel
}
```

The `laravel` HTTP handler serves the Laravel Go application for requests to this site.

### Run the application

From the project root, run:

```sh
go run . run
```

Open <http://localhost:8000>.

### Run Laravel commands

Run Laravel Go console commands by placing `laravel` before the command:

```sh
go run . laravel migrate
go run . laravel route:list
```

See [Laravel Go](https://github.com/laravel/go) for application setup and available commands.
