package repository

import (
	"pkm/backend/database"
	"pkm/backend/domain"

	"gorm.io/gorm"
)

type PokemonRepository struct {
	db *gorm.DB
}

func NewPokemonRepository() *PokemonRepository {
	return &PokemonRepository{db: database.DB}
}

func (r *PokemonRepository) GetCatalog(page int, limit int) ([]domain.PokemonCatalogItem, int64, error) {
	var catalog []domain.PokemonCatalogItem
	var total int64

	r.db.Table("POKEMON").Count(&total)

	startRow := ((page - 1) * limit) + 1
	endRow := page * limit

	qryPokemon := `
		SELECT 
			UUID_TO_CHAR(p.POKEMON_ID) AS POKEMON_ID, 
			p.POKEMON_NAME, 
			a.TYPING_ONE, 
			a.TYPING_TWO, 
			a.RAW_COUNT, 
			a.VIABILITY_CEILING
		FROM POKEMON p
		INNER JOIN POKEMON_ATTRIBUTES a ON p.POKEMON_ID = a.POKEMON_ID
		ORDER BY a.RAW_COUNT DESC
		ROWS ? TO ?
	`

	if err := r.db.Raw(qryPokemon, startRow, endRow).Scan(&catalog).Error; err != nil {
		return nil, 0, err
	}

	qryMoves := `
		SELECT MOVE, PERCENT_USAGE
		FROM V_PokemonMoves 
		WHERE POKEMON_ID = CHAR_TO_UUID(?)
		ORDER BY PERCENT_USAGE DESC
		ROWS 1 TO 4
	`

	for i := range catalog {
		var moves []domain.MoveUsage
		if err := r.db.Raw(qryMoves, catalog[i].PokemonID).Scan(&moves).Error; err == nil {
			catalog[i].TopMoves = moves
		}
	}

	return catalog, total, nil
}
