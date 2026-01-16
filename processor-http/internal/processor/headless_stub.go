package processor

import (
	"fmt"

	"parser/shared/models"
)

// processHeadlessIfNeeded  заглушка, если задача помечена как RequiresHeadless,
func (p *Processor) processHeadlessIfNeeded(cmdData *models.CommandData, url string) error {
	return fmt.Errorf("headless is not supported in processor-http: siteID=%d url=%s", cmdData.SiteID, url)
}
