package app

import (
	"context"
	"fmt"
	"strconv"

	sharedStorage "parser/shared/storage"
)

// GetSites - возвращает все сайты
func (s *Service) GetSites(ctx context.Context) ([]sharedStorage.Site, error) {
	st := sharedStorage.NewDBStorage(s.db)
	return st.GetSites()
}

// GetBrands - возвращает все марки
func (s *Service) GetBrands(ctx context.Context) ([]sharedStorage.Brand, error) {
	st := sharedStorage.NewDBStorage(s.db)
	return st.GetBrands()
}

// -------- settings/site --------

func (s *Service) SaveSiteSettings(
	ctx context.Context,
	site sharedStorage.Site,
	periods []sharedStorage.RequestPeriod,
	requests []sharedStorage.SiteRequest,
	patterns []sharedStorage.Pattern,
) (map[string]any, error) {

	st := sharedStorage.NewDBStorage(s.db)

	siteID, err := st.SaveSiteSettings(site, periods, requests, patterns)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"message": "Сайт и настройки успешно сохранены",
		"site_id": siteID,
	}, nil
}

func (s *Service) GetSiteSettings(ctx context.Context, id string) (map[string]any, error) {
	siteID, err := strconv.Atoi(id)
	if err != nil {
		return nil, fmt.Errorf("invalid site id %q: %w", id, err)
	}

	st := sharedStorage.NewDBStorage(s.db)

	res, err := st.GetSiteSettings(siteID)
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, nil
	}

	out := make(map[string]any, len(res))
	for k, v := range res {
		out[k] = v
	}
	return out, nil
}

func (s *Service) UpdateSite(ctx context.Context, id string, payload map[string]any) (map[string]any, error) {
	return s.UpdateTableRecord(ctx, "settings_site_name", id, payload)
}

func (s *Service) UpdateSiteSettings(
	ctx context.Context,
	site sharedStorage.Site,
	periods []sharedStorage.RequestPeriod,
	requests []sharedStorage.SiteRequest,
	patterns []sharedStorage.Pattern,
) error {
	st := sharedStorage.NewDBStorage(s.db)
	return st.UpdateSite(site, periods, requests, patterns)
}

func (s *Service) DeleteSite(ctx context.Context, id string) error {
	siteID, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid site id %q: %w", id, err)
	}

	st := sharedStorage.NewDBStorage(s.db)
	return st.DeleteSite(siteID)
}

func (s *Service) GetCommands(ctx context.Context) ([]map[string]any, error) {
	ok, err := s.tableExists(ctx, "commands")
	if err != nil {
		return nil, err
	}
	if !ok {
		return []map[string]any{}, nil
	}
	return s.GetTableData(ctx, "commands", 500, 0)
}
