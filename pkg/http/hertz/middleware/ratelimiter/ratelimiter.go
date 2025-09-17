package ratelimiter

import (
	"context"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/go-redis/redis_rate/v10"
	"github.com/natserract/mini-evv-logger/pkg/apiresponse"
	"github.com/natserract/mini-evv-logger/pkg/errs"
	"github.com/natserract/mini-evv-logger/pkg/logger"
	"github.com/redis/go-redis/v9"
)

type RateLimiterMiddlewareOptions struct {
	Count  int
	Period time.Duration
}

func RateLimiterMiddleware(log logger.Logger, redisClient *redis.Client, opts RateLimiterMiddlewareOptions) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		limiter := redis_rate.NewLimiter(redisClient)
		m, err := limiter.Allow(ctx, c.ClientIP(), redis_rate.Limit{
			Rate:   opts.Count,
			Burst:  opts.Count,
			Period: opts.Period,
		})
		if err != nil {
			c.JSON(consts.StatusInternalServerError, apiresponse.ErrResponse{
				Code:    errs.ErrServerError.Error(),
				Status:  consts.StatusInternalServerError,
				Message: errs.ErrorDescriptions[errs.ErrServerError],
			})
			c.Abort()
			return
		}

		if m.Remaining <= 0 {
			log.Warnf("client request too frequently %s", c.ClientIP())
			c.JSON(consts.StatusTooManyRequests, apiresponse.ErrResponse{
				Code:    errs.ErrTooManyRequests.Error(),
				Status:  consts.StatusTooManyRequests,
				Message: errs.ErrorDescriptions[errs.ErrTooManyRequests],
			})
			c.Abort()
			return
		}

		c.Next(ctx)
	}
}
