package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/JabezJesudasonJena/go-api/internal/env"
	"github.com/jackc/pgx/v5"
)

func main() {
	ctx := context.Background()

	cfg := config{
		addr: ":8080",
		db: dbConfig{
			dsn: env.GetString("", "postgresql://products:products@localhost:5432/products?sslmode=disable"),
		},
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	conn, err := pgx.Connect(ctx, cfg.db.dsn)
	if err != nil {
		slog.Error("database connection error:", "error", err)
		//panic(err)
		os.Exit(1)
	}

	defer conn.Close(ctx)

	logger.Info("database connection established:", "dsn", cfg.db.dsn)

	api := application{
		config: cfg,
		db:     conn,
	}

	if err := api.run(api.mount()); err != nil {
		slog.Error("server failed to start", "error", err)
		os.Exit(1)
	}

}
