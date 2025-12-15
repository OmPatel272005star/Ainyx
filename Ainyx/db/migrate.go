package db

import "context"

func Migrate() error {
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		name TEXT NOT NULL,
		dob DATE NOT NULL
	);
	`
	_, err := Pool.Exec(context.Background(), query)
	return err
}
