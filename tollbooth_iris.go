// Package tollbooth_iris provides rate-limiting middleware for Iris.
package tollbooth_iris

import (
	"github.com/didip/tollbooth/v9"
	"github.com/didip/tollbooth/v9/limiter"
	"github.com/kataras/iris/v12"
)

// LimitHandler returns Iris middleware that rate-limits requests with lmt.
func LimitHandler(lmt *limiter.Limiter) iris.Handler {
	return func(ctx iris.Context) {
		httpError := tollbooth.LimitByRequest(lmt, ctx.ResponseWriter(), ctx.Request())
		if httpError == nil {
			ctx.Next()
			return
		}

		ctx.StopExecution()
		lmt.ExecOnLimitReached(ctx.ResponseWriter(), ctx.Request())
		if lmt.GetOverrideDefaultResponseWriter() {
			return
		}
		ctx.Header("Content-Type", lmt.GetMessageContentType())
		ctx.StatusCode(httpError.StatusCode)
		ctx.WriteString(httpError.Message)
	}
}
