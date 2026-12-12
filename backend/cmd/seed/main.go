package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/mmaglione1/geekit/backend/internal/config"
	"github.com/mmaglione1/geekit/backend/internal/database"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	if err := run(logger); err != nil {
		logger.Error("seed failed", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := database.Migrate(ctx, pool); err != nil {
		return err
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := seedCatalog(ctx, tx); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit seed tx: %w", err)
	}

	logger.Info("catalog seed completed successfully")
	return nil
}

func seedCatalog(ctx context.Context, tx pgx.Tx) error {
	var charlyID, radioheadID string

	err := tx.QueryRow(ctx, `
		INSERT INTO artists (name, slug, style, biography, artistic_decisions)
		VALUES (
			'Charly García',
			'charly-garcia',
			'Rock sinfónico, New Wave, Pop Rock argentino',
			'Figura central del rock en español desde Sui Generis, La Máquina de Hacer Pájaros y Serú Girán hasta su etapa solista.',
			'En 1983 viajó a Nueva York para grabar Clics Modernos, incorporando cajas de ritmo Roland TR-808 y sintetizadores cuando la escena local aún desconfiaba de la electrónica.'
		)
		ON CONFLICT (slug) DO UPDATE SET
			name = EXCLUDED.name,
			style = EXCLUDED.style,
			biography = EXCLUDED.biography,
			artistic_decisions = EXCLUDED.artistic_decisions,
			updated_at = NOW()
		RETURNING id
	`).Scan(&charlyID)
	if err != nil {
		return fmt.Errorf("upsert artist charly-garcia: %w", err)
	}

	err = tx.QueryRow(ctx, `
		INSERT INTO artists (name, slug, style, biography, artistic_decisions)
		VALUES (
			'Radiohead',
			'radiohead',
			'Art Rock, Rock Alternativo, Electrónica Experimental',
			'Banda británica formada en Abingdon en 1985, reconocida por reinventar su sonido disco tras disco.',
			'Tras el éxito guitarrero de OK Computer, decidieron dejar de lado el formato tradicional de rock para explorar texturas electrónicas, sintetizadores modulares y métricas irregulares en Kid A.'
		)
		ON CONFLICT (slug) DO UPDATE SET
			name = EXCLUDED.name,
			style = EXCLUDED.style,
			biography = EXCLUDED.biography,
			artistic_decisions = EXCLUDED.artistic_decisions,
			updated_at = NOW()
		RETURNING id
	`).Scan(&radioheadID)
	if err != nil {
		return fmt.Errorf("upsert artist radiohead: %w", err)
	}

	// Álbum: Clics Modernos
	var clicsWorkID string
	err = tx.QueryRow(ctx, `
		INSERT INTO works (type, title, slug, release_date, producers)
		VALUES ('ALBUM', 'Clics Modernos', 'clics-modernos', '1983-11-05', ARRAY['Charly García', 'Joe Blaney'])
		ON CONFLICT (slug) DO UPDATE SET
			title = EXCLUDED.title,
			release_date = EXCLUDED.release_date,
			producers = EXCLUDED.producers,
			updated_at = NOW()
		RETURNING id
	`).Scan(&clicsWorkID)
	if err != nil {
		return fmt.Errorf("upsert work clics-modernos: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO work_artists (work_id, artist_id, role)
		VALUES ($1, $2, 'PRIMARY')
		ON CONFLICT (work_id, artist_id) DO NOTHING
	`, clicsWorkID, charlyID); err != nil {
		return fmt.Errorf("link work_artists clics-modernos: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO albums (work_id, release_type)
		VALUES ($1, 'LP')
		ON CONFLICT (work_id) DO NOTHING
	`, clicsWorkID); err != nil {
		return fmt.Errorf("upsert album clics-modernos: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO historical_contexts (work_id, summary, sociocultural_notes)
		VALUES (
			$1,
			'Publicado en noviembre de 1983, pocos días después de las elecciones que marcaron el regreso de la democracia en Argentina.',
			'El álbum captura la transición entre la opresión de la dictadura militar y la efervescencia cultural de los años ochenta.'
		)
		ON CONFLICT (work_id) DO UPDATE SET
			summary = EXCLUDED.summary,
			sociocultural_notes = EXCLUDED.sociocultural_notes,
			updated_at = NOW()
	`, clicsWorkID); err != nil {
		return fmt.Errorf("upsert historical_context clics-modernos: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO creative_contexts (work_id, artist_experience, production_notes)
		VALUES (
			$1,
			'Charly se instaló en Nueva York buscando distancia de la presión mediática en Buenos Aires y absorbió la escena club neoyorquina.',
			'Grabado en Electric Lady Studios junto al ingeniero Joe Blaney usando programaciones de batería electrónica y bajos sintéticos.'
		)
		ON CONFLICT (work_id) DO UPDATE SET
			artist_experience = EXCLUDED.artist_experience,
			production_notes = EXCLUDED.production_notes,
			updated_at = NOW()
	`, clicsWorkID); err != nil {
		return fmt.Errorf("upsert creative_context clics-modernos: %w", err)
	}

	// Canción dentro de Clics Modernos: Nos siguen pegando abajo
	var nosSiguenWorkID string
	err = tx.QueryRow(ctx, `
		INSERT INTO works (type, title, slug, release_date, producers)
		VALUES ('SONG', 'Nos siguen pegando abajo (Pecado mortal)', 'nos-siguen-pegando-abajo', '1983-11-05', ARRAY['Charly García', 'Joe Blaney'])
		ON CONFLICT (slug) DO UPDATE SET
			title = EXCLUDED.title,
			release_date = EXCLUDED.release_date,
			producers = EXCLUDED.producers,
			updated_at = NOW()
		RETURNING id
	`).Scan(&nosSiguenWorkID)
	if err != nil {
		return fmt.Errorf("upsert work nos-siguen-pegando-abajo: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO work_artists (work_id, artist_id, role)
		VALUES ($1, $2, 'PRIMARY')
		ON CONFLICT (work_id, artist_id) DO NOTHING
	`, nosSiguenWorkID, charlyID); err != nil {
		return fmt.Errorf("link work_artists nos-siguen: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO songs (work_id, album_work_id, track_number, duration_seconds, lyrics_explanation)
		VALUES (
			$1,
			$2,
			1,
			206,
			'Combina un ritmo bailable de new wave con una letra cruda sobre la persecución, las razias policiales y el miedo cotidiano durante el final de la dictadura.'
		)
		ON CONFLICT (work_id) DO UPDATE SET
			album_work_id = EXCLUDED.album_work_id,
			track_number = EXCLUDED.track_number,
			duration_seconds = EXCLUDED.duration_seconds,
			lyrics_explanation = EXCLUDED.lyrics_explanation
	`, nosSiguenWorkID, clicsWorkID); err != nil {
		return fmt.Errorf("upsert song nos-siguen: %w", err)
	}

	// Álbum: OK Computer
	var okComputerWorkID string
	err = tx.QueryRow(ctx, `
		INSERT INTO works (type, title, slug, release_date, producers)
		VALUES ('ALBUM', 'OK Computer', 'ok-computer', '1997-05-21', ARRAY['Nigel Godrich', 'Radiohead'])
		ON CONFLICT (slug) DO UPDATE SET
			title = EXCLUDED.title,
			release_date = EXCLUDED.release_date,
			producers = EXCLUDED.producers,
			updated_at = NOW()
		RETURNING id
	`).Scan(&okComputerWorkID)
	if err != nil {
		return fmt.Errorf("upsert work ok-computer: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO work_artists (work_id, artist_id, role)
		VALUES ($1, $2, 'PRIMARY')
		ON CONFLICT (work_id, artist_id) DO NOTHING
	`, okComputerWorkID, radioheadID); err != nil {
		return fmt.Errorf("link work_artists ok-computer: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO albums (work_id, release_type)
		VALUES ($1, 'LP')
		ON CONFLICT (work_id) DO NOTHING
	`, okComputerWorkID); err != nil {
		return fmt.Errorf("upsert album ok-computer: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO historical_contexts (work_id, summary, sociocultural_notes)
		VALUES (
			$1,
			'Lanzado en 1997 en pleno auge de la globalización, el britpop y la expansión masiva de internet y la tecnología de consumo.',
			'Se distanció del optimismo festivo del britpop para retratar la alienación moderna, el hiperconsumo y la ansiedad tecnológica previa al año 2000.'
		)
		ON CONFLICT (work_id) DO UPDATE SET
			summary = EXCLUDED.summary,
			sociocultural_notes = EXCLUDED.sociocultural_notes,
			updated_at = NOW()
	`, okComputerWorkID); err != nil {
		return fmt.Errorf("upsert historical_context ok-computer: %w", err)
	}

	// Fun facts idempotentes (evitamos duplicar si ya existen para la obra)
	if _, err := tx.Exec(ctx, `
		DELETE FROM fun_facts WHERE work_id IN ($1, $2)
	`, clicsWorkID, okComputerWorkID); err != nil {
		return fmt.Errorf("clean seed fun_facts: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO fun_facts (work_id, content)
		VALUES
			($1, 'La portada del álbum es una fotografía tomada por Uberto Sagramoso en una esquina de Manhattan frente a un grafiti que decía "Modern Clix".'),
			($2, 'Gran parte del álbum se grabó en St Catherine''s Court, una mansión histórica del siglo XV cercana a Bath, aprovechando la acústica natural de sus salones y escaleras.')
	`, clicsWorkID, okComputerWorkID); err != nil {
		return fmt.Errorf("insert fun_facts: %w", err)
	}

	return nil
}
