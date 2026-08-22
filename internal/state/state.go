package state

import (
	"github.com/octavio-js/gator/internal/config"
	"github.com/octavio-js/gator/internal/database"
)

type State struct {
	Cfg *config.Config
	DB  *database.Queries
}
