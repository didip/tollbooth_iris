## tollbooth_iris

[Iris](https://github.com/kataras/iris) middleware for rate limiting HTTP requests.

Requires [tollbooth](https://github.com/didip/tollbooth) v9, Iris v12 and Go 1.25 or newer.

## Five Minutes Tutorial

```go
package main

import (
	"github.com/didip/tollbooth/v9"
	"github.com/didip/tollbooth/v9/limiter"
	"github.com/didip/tollbooth_iris"
	"github.com/kataras/iris/v12"
)

func main() {
	app := iris.New()

	// Create a limiter that allows 1 request per second.
	lmt := tollbooth.NewLimiter(1, nil)

	// Pick how to find the client IP address. Defaults to RemoteAddr.
	lmt.SetIPLookup(limiter.IPLookup{
		Name:           "X-Real-IP",
		IndexFromRight: 0,
	})

	app.Get("/", tollbooth_iris.LimitHandler(lmt), func(ctx iris.Context) {
		ctx.WriteString("Hello, world!")
	})

	app.Listen(":8080")
}
```
