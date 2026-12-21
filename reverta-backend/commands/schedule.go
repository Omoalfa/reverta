package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/actions"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("finish-milestone-reviews", actions.FinishReviews).Hourly()
	s.Call("finish-unit-reviews", actions.FinishUnitReviews).Hourly()
	s.Call("charge-rent", actions.ChargeRent).Daily()
}
