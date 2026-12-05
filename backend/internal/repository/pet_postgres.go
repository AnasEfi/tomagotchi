package repository

import (
	"context"
	"tomagotchi/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PetRepository struct {
	db *pgxpool.Pool
}

func NewPetRepository(db *pgxpool.Pool) *PetRepository {
	return &PetRepository{db: db}
}

func (r *PetRepository) InitSchema(ctx context.Context) error {
	query := `
	CREATE TABLE IF NOT EXISTS pets (
		id SERIAL PRIMARY KEY,
		name TEXT NOT NULL,
		photo_url TEXT DEFAULT '',
		hunger INT NOT NULL DEFAULT 80,
		happiness INT NOT NULL DEFAULT 80,
		energy INT NOT NULL DEFAULT 80,
		last_updated TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);
	INSERT INTO pets (id, name, hunger, happiness, energy, last_updated)
	VALUES (1, 'Барсик', 80, 80, 80, NOW())
	ON CONFLICT (id) DO NOTHING;`

	_, err := r.db.Exec(ctx, query)
	return err
}

func (r *PetRepository) GetByID(ctx context.Context, id int) (model.Pet, error) {
	var p model.Pet
	err := r.db.QueryRow(ctx, `
		SELECT id, name, photo_url, hunger, happiness, energy, last_updated
		FROM pets WHERE id = $1
	`, id).Scan(&p.ID, &p.Name, &p.PhotoURL, &p.Hunger, &p.Happiness, &p.Energy, &p.LastUpdated)
	return p, err
}

func (r *PetRepository) UpdateStats(ctx context.Context, p model.Pet) error {
	_, err := r.db.Exec(ctx, `
		UPDATE pets 
		SET hunger = $1, happiness = $2, energy = $3, last_updated = $4
		WHERE id = $5
	`, p.Hunger, p.Happiness, p.Energy, p.LastUpdated, p.ID)
	return err
}

func (r *PetRepository) UpdatePhoto(ctx context.Context, id int, photoURL string) error {
	_, err := r.db.Exec(ctx, `UPDATE pets SET photo_url = $1 WHERE id = $2`, photoURL, id)
	return err
}
