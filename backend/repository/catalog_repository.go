package repository

import (
	"pkm/backend/database"
	"pkm/backend/domain"

	"gorm.io/gorm"
)

type CatalogRepository struct {
	db *gorm.DB
}

func NewCatalogRepository() *CatalogRepository {
	return &CatalogRepository{db: database.DB}
}

func (r *CatalogRepository) GetAbilitiesByPokemon(pokemonID string) ([]domain.Ability, error) {
	var list []domain.Ability

	qry := `
		SELECT DISTINCT a.ABILITY_ID, a.ABILITY, a.PERCENT_USAGE
		FROM POKEMON_ABILITIES_LINK l
		INNER JOIN ABILITIES a ON l.ABILITY_ID = a.ABILITY_ID
		WHERE l.POKEMON_ID = CHAR_TO_UUID(?) -- ◄--- ¡Reconvierte el texto Hexadecimal a binario!
		ORDER BY a.ABILITY ASC
	`
	err := r.db.Raw(qry, pokemonID).Scan(&list).Error
	return list, err
}

func (r *CatalogRepository) GetItems() ([]domain.Item, error) {
	var list []domain.Item

	qry := `
		SELECT MAX(ITEM_ID) AS ITEM_ID, TRIM(ITEM) AS ITEM, MAX(PERCENT_USAGE) AS PERCENT_USAGE
		FROM ITEMS 
		WHERE ITEM IS NOT NULL AND TRIM(ITEM) <> ''
		GROUP BY TRIM(ITEM)
		ORDER BY TRIM(ITEM) ASC
	`

	err := r.db.Raw(qry).Scan(&list).Error
	return list, err
}

// Obtener movimientos legales de un Pokémon específico
func (r *CatalogRepository) GetMovesByPokemon(pokemonID string) ([]string, error) {
	var list []string

	qry := `
		SELECT DISTINCT m.MOVE
		FROM POKEMON_MOVES_LINK l
		INNER JOIN MOVES m ON l.MOVE_ID = m.MOVE_ID
		WHERE l.POKEMON_ID = CHAR_TO_UUID(?)
		ORDER BY m.MOVE ASC
	`

	rows, err := r.db.Raw(qry, pokemonID).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var move string
		if err := rows.Scan(&move); err == nil {
			list = append(list, move)
		}
	}
	return list, nil
}
