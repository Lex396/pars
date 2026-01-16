package app

import (
	"fmt"
	"strings"

	sharedStorage "parser/shared/storage"
)

// buildURLForSiteNumber строит URL по settings_site_request для конкретного siteID
func buildURLForSiteNumber(st *sharedStorage.DBStorage, siteID int, number string) (string, error) {
	number = strings.TrimSpace(number)
	if number == "" {
		return "", fmt.Errorf("empty number")
	}

	reqs, err := st.GetSiteRequestsBySite(siteID)
	if err != nil {
		return "", fmt.Errorf("GetSiteRequestsBySite(siteID=%d): %w", siteID, err)
	}
	if len(reqs) == 0 {
		return "", fmt.Errorf("site_id=%d: no settings_site_request rows", siteID)
	}

	filtered := reqs
	{
		tmp := make([]sharedStorage.SiteRequest, 0, len(reqs))
		for _, r := range reqs {
			if r.Depth == "1" {
				tmp = append(tmp, r)
			}
		}
		if len(tmp) > 0 {
			filtered = tmp
		}
	}

	m := make(map[string]string, len(filtered))
	for _, r := range filtered {
		k := strings.ToLower(strings.TrimSpace(r.Name))
		v := strings.TrimSpace(r.Value)
		if k != "" {
			m[k] = v
		}
	}

	base := m["base"]
	if base == "" {
		return "", fmt.Errorf("site_id=%d: missing setting 'base'", siteID)
	}

	part := m["number"]
	if part == "" {
		part = m["path"]
	}

	pref := m["pref"]
	if pref == "" {
		pref = m["prefix"]
	}

	if strings.HasPrefix(base, "//") && pref != "" {
		base = pref + base
	} else if !strings.Contains(base, "://") && pref != "" {
		base = pref + "//" + strings.TrimLeft(base, "/")
	}

	url := strings.TrimRight(base, "/")
	if part != "" {
		url = url + "/" + strings.TrimLeft(part, "/")
	}

	if strings.Contains(url, "{number}") {
		url = strings.ReplaceAll(url, "{number}", number)
	} else {
		url = url + number
	}

	return url, nil
}
