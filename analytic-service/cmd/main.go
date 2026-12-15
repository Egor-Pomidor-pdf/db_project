package main

import (
	"context"

	"github.com/Egor-Pomidor-pdf/db_project/analytic-service/internal"
)

func main() {
	ctx := context.Background()
	internal.New(ctx).Run(ctx)
}
