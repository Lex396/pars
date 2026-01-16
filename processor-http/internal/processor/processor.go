package processor

import (
	"parser/processor-http/internal/settings"
	"parser/shared/storage"
	"sync"
)

type Processor struct {
	DbCodeGetter storage.CodeGetter
	Cfg          *settings.SettingsProvider
	DbSettings   storage.SettingsStorage
	mu           sync.Mutex
}

func NewProcessor(db *storage.DBStorage, cfg *settings.SettingsProvider) *Processor {
	return &Processor{
		DbCodeGetter: db,
		Cfg:          cfg,
		DbSettings:   db,
	}
}
