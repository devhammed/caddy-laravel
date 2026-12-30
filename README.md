# caddy-laravel

A Caddy HTTP handler for serving Laravel Go applications.

## Requirements

- Go 1.27 or later
- Laravel Go 0.x

## Getting Started

The fastest way to get started is to use the [caddy-laravel-starter](https://github.com/devhammed/caddy-laravel-starter) GitHub template. Select **Use this template** > **Create a new repository**, then clone your new repository and enter the project directory:

```sh
git clone https://github.com/<your-username>/<your-repository>.git
cd <your-repository>
```

<details>
<summary>Manual setup</summary>

To run your existing or newly created Laravel Go application with Caddy, install the [Laravel CLI](https://github.com/laravel/go) if needed, then create your application using `laravel new example-app --go` if you have not done so already, and change into the application directory, then follow the steps below:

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

</details>

## Run the application

From the project root, run:

```sh
go run . run
```

Open <http://localhost:8000> to view the application in your browser.

## Run Laravel commands

To ensure compatibility with the original Laravel Go template, Caddy CLI will automatically fallback to Laravel commands if the first argument is not a recognized command.

For example, to run migrations or list routes, you can use:

```sh
go run . migrate
go run . route:list
```

See [Laravel Go documentation](https://laravel.com/go/docs) for application setup and available commands.
