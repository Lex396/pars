package app

import (
	"context"

	sharedStorage "parser/shared/storage"
)

type TableDataResponse struct {
	Columns    []string         `json:"columns"`
	Data       []map[string]any `json:"data"`
	PrimaryKey string           `json:"primary_key"`
}

func (s *Service) tableExists(ctx context.Context, table string) (bool, error) {
	_ = ctx
	st := sharedStorage.NewDBStorage(s.db)
	return st.TableExists(table)
}

func (s *Service) GetTables(ctx context.Context) ([]string, error) {
	_ = ctx
	st := sharedStorage.NewDBStorage(s.db)
	return st.GetTables()
}

func (s *Service) GetTableData(ctx context.Context, table string, limit, offset int) ([]map[string]any, error) {
	_ = ctx
	st := sharedStorage.NewDBStorage(s.db)
	return st.GetTableDataByName(table, limit, offset)
}

func (s *Service) AddTableRecord(ctx context.Context, table string, payload map[string]any) (map[string]any, error) {
	_ = ctx
	st := sharedStorage.NewDBStorage(s.db)
	return st.AddTableRecordRow(table, payload)
}

func (s *Service) UpdateTableRecord(ctx context.Context, table string, id string, payload map[string]any) (map[string]any, error) {
	_ = ctx
	st := sharedStorage.NewDBStorage(s.db)
	return st.UpdateTableRecordRow(table, id, payload)
}

func (s *Service) DeleteTableRecord(ctx context.Context, table string, id string) error {
	_ = ctx
	st := sharedStorage.NewDBStorage(s.db)
	return st.DeleteTableRecordByID(table, id)
}

func (s *Service) FilterTableData(ctx context.Context, table string, filters map[string]any, limit, offset int) ([]map[string]any, error) {
	_ = ctx
	st := sharedStorage.NewDBStorage(s.db)
	return st.FilterTableData(table, filters, limit, offset)
}

func (s *Service) GetTableDataWithMeta(ctx context.Context, table string, limit, offset int) (TableDataResponse, error) {
	_ = ctx
	st := sharedStorage.NewDBStorage(s.db)

	data, cols, err := st.GetTableDataByNameWithColumns(table, limit, offset)
	if err != nil {
		return TableDataResponse{}, err
	}

	pk, err := st.GetPrimaryKeyColumn(table)
	if err != nil {
		return TableDataResponse{}, err
	}

	return TableDataResponse{Columns: cols, Data: data, PrimaryKey: pk}, nil
}

func (s *Service) FilterTableDataWithMeta(ctx context.Context, table string, filters map[string]any, limit, offset int) (TableDataResponse, error) {
	_ = ctx
	st := sharedStorage.NewDBStorage(s.db)

	data, cols, err := st.FilterTableDataWithColumns(table, filters, limit, offset)
	if err != nil {
		return TableDataResponse{}, err
	}

	pk, err := st.GetPrimaryKeyColumn(table)
	if err != nil {
		return TableDataResponse{}, err
	}

	return TableDataResponse{Columns: cols, Data: data, PrimaryKey: pk}, nil
}
