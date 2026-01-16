package browser

import (
	"context"
	"errors"
	"fmt"
	"github.com/PuerkitoBio/goquery"
	"github.com/chromedp/chromedp"
	"log"
	"math/rand"
	"net/url"
	"os"
	"parser/shared/logger"
	"path/filepath"
	"strings"
	"time"
)

type HeadlessClient struct {
	userDataDir string
	browserCtx  context.Context
	cancel      context.CancelFunc
}

type TableData struct {
	DetailName string
	Tables     []string
}

func NewHeadlessClient(userDataDir string) *HeadlessClient {
	allocCtx, _ := chromedp.NewExecAllocator(context.Background(),
		append(chromedp.DefaultExecAllocatorOptions[:],
			chromedp.UserDataDir(userDataDir),
			chromedp.NoFirstRun,
			chromedp.NoDefaultBrowserCheck,
			chromedp.Flag("headless", true),
			chromedp.Flag("disable-gpu", true),
			chromedp.Flag("disable-extensions", true),
			chromedp.Flag("disable-background-networking", true),
			chromedp.Flag("no-sandbox", true),
			chromedp.WindowSize(1000, 2000),
		)...,
	)

	browserCtx, cancel := chromedp.NewContext(
		allocCtx,
		chromedp.WithDebugf(log.Printf),
	)

	return &HeadlessClient{
		userDataDir: userDataDir,
		browserCtx:  browserCtx,
		cancel:      cancel,
	}
}

// закрытие браузера при остановке сервиса
func (c *HeadlessClient) Close() {
	if c.cancel != nil {
		c.cancel()
	}
}

// ResetSession сброс сессии
func (c *HeadlessClient) ResetSession() error {
	logger.Info("Сброс сессии браузера")
	if err := os.RemoveAll(c.userDataDir); err != nil {
		return err
	}
	return os.MkdirAll(c.userDataDir, os.ModePerm)
}

func (c *HeadlessClient) LoadHTML(ctx context.Context, url string, targetBrands []string) ([]TableData, error) {
	logger.Info(fmt.Sprintf("LoadHTML: Начало загрузки страницы: %s", url))

	taskCtx, cancel := chromedp.NewContext(c.browserCtx)
	defer cancel()

	taskCtx, cancelTimeout := context.WithTimeout(taskCtx, 100*time.Second)
	defer cancelTimeout()

	// Переход на исходный URL
	if err := c.runTasks(taskCtx, "navigate_main",
		chromedp.Navigate(url),
		chromedp.WaitReady("body", chromedp.ByQuery),
	); err != nil {
		logger.Warn(fmt.Sprint("LoadHTML: Ошибка навигации ", err))
		return nil, err
	}
	c.saveScreenshot(taskCtx, "loadhtml_after_initial_navigate")

	// Получить HTML, искать маркер необходимости регистрации
	var htmlContent string
	if err := c.runTasks(taskCtx, "get_main_html",
		chromedp.OuterHTML("html", &htmlContent, chromedp.ByQuery),
	); err != nil {
		logger.Warn(fmt.Sprint("LoadHTML: Ошибка получения HTML ", err))
		return nil, err
	}

	marker := `<span> Для увеличения количества запросов, пожалуйста, <a href="/Profile/Login?pm=3">зарегистрируйтесь</a>.</span>`
	if strings.Contains(htmlContent, marker) {
		logger.Info("LoadHTML: Обнаружен маркер регистрации, выполняем авторизацию")

		// На главную — до логина
		if err := c.runTasks(taskCtx, "navigate_home_before_login",
			chromedp.Navigate("https://exist.ru/"),
			chromedp.WaitReady("body", chromedp.ByQuery),
		); err != nil {
			logger.ErrorMsg("LoadHTML: Не удалось перейти на главную", err)
			return nil, err
		}
		c.saveScreenshot(taskCtx, "login_before_open")

		// Авторизация
		if err := c.performLogin(taskCtx, "dmitriivorotnikov@icloud.com", "Vorotnikov1989"); err != nil {
			logger.ErrorMsg("LoadHTML: Авторизация не удалась", err)
			return nil, err
		}
		c.saveScreenshot(taskCtx, "login_after_success")

		// Возвращаемся на исходный URL
		if err := c.runTasks(taskCtx, "navigate_back_after_login",
			chromedp.Navigate(url),
			chromedp.WaitReady("body", chromedp.ByQuery),
		); err != nil {
			logger.ErrorMsg("LoadHTML: Ошибка повторной загрузки после авторизации", err)
			return nil, err
		}
		// Обновляем HTML после авторизации
		if err := c.runTasks(taskCtx, "get_main_html_after_login",
			chromedp.OuterHTML("html", &htmlContent, chromedp.ByQuery),
		); err != nil {
			logger.ErrorMsg("LoadHTML: Ошибка получения HTML после логина", err)
			return nil, err
		}
		c.saveScreenshot(taskCtx, "loadhtml_after_revisit")
	}

	// Парсинг
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlContent))
	if err != nil {
		logger.Warn(fmt.Sprint("LoadHTML: Ошибка парсинга HTML ", err))
		return nil, err
	}
	return c.processInfoLinks(taskCtx, doc, url, targetBrands)
}

func (c *HeadlessClient) performLogin(ctx context.Context, username, password string) error {
	logger.Info("performLogin: старт авторизации...")

	loginBtnSel := `div.h`
	formSel := `#loginForm`
	loginInput := `#login`
	passInput := `#pass`
	submitBtn := `#btnLogin`

	// Открыть форму
	c.saveScreenshot(ctx, "login_before_open_form")
	if err := c.runTasks(ctx, "open_login_form",
		chromedp.WaitVisible(loginBtnSel, chromedp.ByQuery),
		chromedp.Click(loginBtnSel, chromedp.ByQuery),
		chromedp.WaitVisible(formSel, chromedp.ByQuery),
	); err != nil {
		logger.ErrorMsg("performLogin: ошибка при открытии формы авторизации", err)
		return fmt.Errorf("ошибка при открытии формы авторизации: %w", err)
	}
	c.saveScreenshot(ctx, "login_after_open_form")

	// Логин
	if err := c.runTasks(ctx, "fill_login",
		chromedp.WaitReady(loginInput, chromedp.ByID),
		chromedp.Focus(loginInput, chromedp.ByID),
		chromedp.SendKeys(loginInput, username, chromedp.ByID),
	); err != nil {
		logger.ErrorMsg("performLogin: ошибка при вводе логина", err)
		return fmt.Errorf("ошибка при вводе логина: %w", err)
	}
	c.saveScreenshot(ctx, "login_after_username")

	// Пароль
	if err := c.runTasks(ctx, "fill_password",
		chromedp.WaitReady(passInput, chromedp.ByID),
		chromedp.Focus(passInput, chromedp.ByID),
		chromedp.SendKeys(passInput, password, chromedp.ByID),
	); err != nil {
		logger.ErrorMsg("performLogin: ошибка при вводе пароля", err)
		return fmt.Errorf("ошибка при вводе пароля: %w", err)
	}

	// Отправить форму
	c.saveScreenshot(ctx, "login_before_submit")
	if err := c.runTasks(ctx, "submit_login",
		chromedp.Click(submitBtn, chromedp.ByID),
		chromedp.WaitReady(`body`, chromedp.ByQuery),
	); err != nil {
		logger.ErrorMsg("performLogin: ошибка при отправке формы", err)
		return fmt.Errorf("ошибка при отправке формы: %w", err)
	}

	// Проверка «Заказы/Баланс»
	var ordersExists, balanceExists bool
	if err := c.runTasks(ctx, "check_login_success",
		chromedp.EvaluateAsDevTools(`document.querySelector('a[href="/Profile/Orders/"]') !== null`, &ordersExists),
		chromedp.EvaluateAsDevTools(`document.querySelector('a[href="/Profile/Balance/"]') !== null`, &balanceExists),
	); err != nil {
		logger.ErrorMsg("performLogin: ошибка при проверке элементов авторизации", err)
		return fmt.Errorf("ошибка при проверке успешной авторизации: %w", err)
	}
	c.saveScreenshot(ctx, "login_after_submit")

	if ordersExists && balanceExists {
		logger.Info("performLogin: авторизация прошла успешно")
		return nil
	}
	logger.Warn("performLogin: авторизация не удалась — элементы Заказы или Баланс не найдены")
	return errors.New("авторизация не удалась — не найдены элементы Заказы или Баланс")
}

func (c *HeadlessClient) processInfoLinks(ctx context.Context, doc *goquery.Document, baseURL string, targetBrands []string) ([]TableData, error) {
	logger.Debug(fmt.Sprint("processInfoLinks: начинаем обработку ссылок ", baseURL))

	var results []TableData
	limit := 4
	count := 0

	// Перебираем row-container
	doc.Find(`div.row-container`).EachWithBreak(func(i int, container *goquery.Selection) bool {
		if limit > 0 && count >= limit {
			return false
		}

		// ищем <a class="info">
		info := container.Find(`a.info`)
		if info.Length() == 0 {
			return true
		}

		// проверяем, что внутри есть <span class="appl">
		if info.Find("span.appl").Length() == 0 {
			return true
		}

		// получаем ссылку
		href, exists := info.Attr("href")
		if !exists || strings.TrimSpace(href) == "" {
			return true
		}

		fullURL := resolveURL(baseURL, href)
		logger.Debug(fmt.Sprint("processInfoLinks: обрабатываем ссылку ", fullURL))

		data := c.handleInfoLink(ctx, fullURL, targetBrands)
		if data != nil {
			results = append(results, data...)
		}

		count++
		return true
	})

	logger.Debug(fmt.Sprint("processInfoLinks: всего обработано ссылок ", count))
	return results, nil
}

func (c *HeadlessClient) handleInfoLink(ctx context.Context, url string, targetBrands []string) []TableData {
	logger.Debug(fmt.Sprint("handleInfoLink: открываем ссылку в новой вкладке ", url))

	//  Создаём НОВУЮ вкладку
	tabCtx, tabCancel := chromedp.NewContext(ctx)
	defer tabCancel()

	// Отдельный таймаут на обработку одной info-страницы
	taskCtx, cancel := context.WithTimeout(tabCtx, 100*time.Second)
	defer cancel()

	//  Переходим по прямому URL (без клика по href)
	if err := c.runTasks(taskCtx, "open_info_new_tab",
		chromedp.Navigate(url),
		chromedp.WaitReady("body", chromedp.ByQuery),
	); err != nil {
		logger.Warn(fmt.Sprint("handleInfoLink: не удалось открыть страницу в новой вкладке ", err))
		return nil
	}

	// ожидание #ctl00_b_ctl00_hlMainLink
	if err := c.runTasks(taskCtx, "wait_detail_anchor",
		chromedp.WaitVisible(`#ctl00_b_ctl00_hlMainLink`, chromedp.ByID),
	); err != nil {
		if err2 := c.runTasks(taskCtx, "wait_tabs_fallback",
			chromedp.WaitVisible(`a[name="ctl00_b_ctl00_bmTabs"]`, chromedp.ByQuery),
		); err2 != nil {
			logger.Warn(fmt.Sprint("handleInfoLink: маркеры страницы не появились ", err))
			c.saveScreenshot(taskCtx, "info_open_failed")
			return nil
		}
	}

	c.saveScreenshot(taskCtx, "info_opened")

	//  Название детали
	var detailName string
	if err := c.runTasks(taskCtx, "get_detail_name",
		chromedp.Text(`a#ctl00_b_ctl00_hlMainLink`, &detailName, chromedp.ByQuery),
	); err != nil || strings.TrimSpace(detailName) == "" {
		logger.Warn(fmt.Sprint("handleInfoLink: detail name не найден ", err))
		return nil
	}

	detailName = strings.ToUpper(strings.TrimSpace(detailName))
	for _, b := range targetBrands {
		if strings.Contains(detailName, strings.ToUpper(b)) {
			logger.Debug(fmt.Sprint("handleInfoLink: заголовок содержит бренд, пропускаем ссылку ", detailName))
			return nil
		}
	}

	//  Открыть "Применимость"
	c.saveScreenshot(taskCtx, "applicability_before_click")
	if err := c.runTasks(taskCtx, "open_applicability",
		chromedp.Click(`//a[contains(text(), "Применимость")]`, chromedp.BySearch),
		chromedp.Sleep(400*time.Millisecond),
		chromedp.WaitVisible(`#ctl00_b_ctl00_updProducer`, chromedp.ByID),
	); err != nil {
		logger.Warn(fmt.Sprint("handleInfoLink: не удалось нажать 'Применимость' ", err))
		return nil
	}
	c.saveScreenshot(taskCtx, "applicability_after_open")

	//  Парсинг блока производителей
	var results []TableData

	var brandHTML string
	if err := c.runTasks(taskCtx, "get_producers_html",
		chromedp.OuterHTML(`#ctl00_b_ctl00_updProducer`, &brandHTML, chromedp.ByID),
	); err != nil {
		logger.Warn(fmt.Sprint("handleInfoLink: не удалось получить HTML брендов ", err))
		return nil
	}

	brandDoc, err := goquery.NewDocumentFromReader(strings.NewReader(brandHTML))
	if err != nil {
		logger.Warn(fmt.Sprint("handleInfoLink: ошибка парсинга HTML брендов ", err))
		return nil
	}

	for _, targetBrand := range targetBrands {
		logger.Debug(fmt.Sprint("handleInfoLink: ищем бренд ", targetBrand))

		var brandHref string
		brandDoc.Find(`a[id^="ctl00_b_ctl00_repProducer_ctl"]`).EachWithBreak(func(i int, s *goquery.Selection) bool {
			name := strings.ToUpper(strings.TrimSpace(s.Text()))
			if name == strings.ToUpper(targetBrand) {
				if href, ok := s.Attr("href"); ok {
					brandHref = href
					return false
				}
			}
			return true
		})

		if brandHref == "" {
			logger.Debug(fmt.Sprint("handleInfoLink: бренд не найден в списке ", targetBrand))
			continue
		}

		if data := c.handleBrand(taskCtx, brandHref, targetBrand, detailName); data != nil {
			results = append(results, *data)
		}

		// Вернуться в таб "Применимость" для следующего бренда
		_ = c.runTasks(taskCtx, "reopen_applicability_for_next_brand",
			chromedp.Click(`//a[contains(text(), "Применимость")]`, chromedp.BySearch),
			chromedp.Sleep(400*time.Millisecond),
			chromedp.WaitVisible(`#ctl00_b_ctl00_updProducer`, chromedp.ByID),
		)
		c.saveScreenshot(taskCtx, "applicability_reopened")
	}

	return results
}

func (c *HeadlessClient) handleBrand(ctx context.Context, brandHref, brand, detailName string) *TableData {
	logger.Debug(fmt.Sprint("handleBrand: обрабатываем бренд ", brand))

	brandCtx, cancel := context.WithTimeout(ctx, 100*time.Second)
	defer cancel()

	c.saveScreenshot(brandCtx, fmt.Sprintf("brand_%s_before_click", brand))
	if err := c.runTasks(brandCtx, "click_brand",
		chromedp.Click(fmt.Sprintf(`a[href="%s"]`, brandHref), chromedp.ByQuery),
		chromedp.Sleep(500*time.Millisecond),
		chromedp.WaitVisible(`#ctl00_b_ctl00_updModel`, chromedp.ByID),
	); err != nil {
		logger.Debug(fmt.Sprint("handleBrand: не удалось кликнуть по бренду ", brand))
		return nil
	}
	c.saveScreenshot(brandCtx, fmt.Sprintf("brand_%s_after_click_models_visible", brand))

	var modelHTML string
	if err := c.runTasks(brandCtx, "get_models_html",
		chromedp.OuterHTML(`#ctl00_b_ctl00_updModel`, &modelHTML, chromedp.ByID),
	); err != nil {
		logger.Debug(fmt.Sprint("handleBrand: не удалось получить HTML моделей ", brand))
		return nil
	}
	c.saveScreenshot(brandCtx, fmt.Sprintf("brand_%s_models_block_captured", brand))

	modelDoc, err := goquery.NewDocumentFromReader(strings.NewReader(modelHTML))
	if err != nil {
		logger.Debug(fmt.Sprint("handleBrand: ошибка парсинга моделей ", err))
		return nil
	}

	var allRows []string
	modelDoc.Find(`a[id^="ctl00_b_ctl00_repModel_ctl"]`).Each(func(i int, sel *goquery.Selection) {
		select {
		case <-brandCtx.Done():
			return
		default:
			modelName := strings.TrimSpace(sel.Text())
			if modelName == "" {
				return
			}
			modelID := sel.AttrOr("id", "")
			logger.Debug(fmt.Sprint("handleBrand: обрабатываем модель ", modelName))
			rows := c.clickModelAndExtractTables(brandCtx, modelName, modelID)
			allRows = append(allRows, rows...)

			time.Sleep(time.Duration(rand.Intn(1500)+800) * time.Millisecond)
		}
	})

	if len(allRows) == 0 {
		logger.Debug(fmt.Sprint("handleBrand: для бренда нет строк ", brand))
		return nil
	}
	return &TableData{
		DetailName: fmt.Sprintf("%s %s", brand, detailName),
		Tables:     []string{strings.Join(allRows, "\n")},
	}
}

func (c *HeadlessClient) clickModelAndExtractTables(ctx context.Context, modelName, modelID string) []string {
	logger.Debug(fmt.Sprint("clickModelAndExtractTables: обрабатываем модель ", modelName))

	click := func() error {
		c.saveScreenshot(ctx, fmt.Sprintf("model_%s_before_click", modelName))
		err := c.runTasks(ctx, "click_model",
			chromedp.Click(fmt.Sprintf(`a[id="%s"]`, modelID), chromedp.ByQuery),
			chromedp.WaitVisible(`#ctl00_b_ctl00_gvEngines`, chromedp.ByID),
			chromedp.Sleep(1*time.Second),
		)
		c.saveScreenshot(ctx, fmt.Sprintf("model_%s_after_click_table_visible", modelName))
		return err
	}

	if err := click(); err != nil {
		logger.Warn(fmt.Sprint("clickModelAndExtractTables: первая попытка клика не удалась ", err))
		if err := click(); err != nil {
			logger.Warn(fmt.Sprint("clickModelAndExtractTables: вторая попытка клика также не удалась ", err))
			return nil
		}
	}

	var rows []string
	addRows := func() {
		var tableHTML string
		if err := c.runTasks(ctx, "get_engines_table_html",
			chromedp.OuterHTML(`#ctl00_b_ctl00_gvEngines`, &tableHTML, chromedp.ByID),
		); err != nil {
			logger.Warn(fmt.Sprint("clickModelAndExtractTables: не удалось получить таблицу ", err))
			return
		}

		doc, _ := goquery.NewDocumentFromReader(strings.NewReader(tableHTML))
		doc.Find("tr").Each(func(i int, row *goquery.Selection) {
			var cols []string
			row.Find("td, th").Each(func(j int, cell *goquery.Selection) {
				cols = append(cols, strings.TrimSpace(cell.Text()))
			})
			if len(cols) == 0 {
				return
			}
			cols = append([]string{modelName}, cols...)
			rows = append(rows, strings.Join(cols, "\t"))
		})
		logger.Debug(fmt.Sprint("clickModelAndExtractTables: добавлено строк ", len(rows)))
	}

	// Первая страница
	addRows()

	// Пагинация
	var pagerHTML string
	if err := c.runTasks(ctx, "get_pager_html",
		chromedp.OuterHTML(`#ctl00_b_ctl00_ucPagerFoot`, &pagerHTML, chromedp.ByID),
	); err == nil && strings.TrimSpace(pagerHTML) != "" {
		pagerDoc, _ := goquery.NewDocumentFromReader(strings.NewReader(pagerHTML))
		pagerDoc.Find(`a[onclick*="__doPostBack"]`).Each(func(i int, sel *goquery.Selection) {
			onclick, _ := sel.Attr("onclick")
			if onclick == "" {
				return
			}
			c.saveScreenshot(ctx, fmt.Sprintf("model_%s_pager_before_click_%d", modelName, i+1))
			if err := c.runTasks(ctx, "click_pager_link",
				chromedp.Click(fmt.Sprintf(`a[onclick="%s"]`, onclick), chromedp.ByQuery),
				chromedp.WaitVisible(`#ctl00_b_ctl00_gvEngines`, chromedp.ByID),
				chromedp.Sleep(1*time.Second),
			); err == nil {
				c.saveScreenshot(ctx, fmt.Sprintf("model_%s_pager_after_click_%d", modelName, i+1))
				addRows()
			}
		})
	}

	return rows
}

func (c *HeadlessClient) runTasks(ctx context.Context, _ string, actions ...chromedp.Action) error {
	return chromedp.Run(ctx, actions...)
}

func resolveURL(baseStr, ref string) string {
	base, err := url.Parse(baseStr)
	if err != nil {
		return ref
	}
	href, err := url.Parse(ref)
	if err != nil {
		return ref
	}
	return base.ResolveReference(href).String()
}

func (c *HeadlessClient) saveScreenshot(ctx context.Context, name string) {
	var buf []byte
	if err := chromedp.Run(ctx, chromedp.CaptureScreenshot(&buf)); err != nil {
		logger.Warn(fmt.Sprint("Ошибка снятия скриншота ", err))
		return
	}
	ts := time.Now().Format("20060102_150405.000")
	fileName := fmt.Sprintf("%s_%s.png", ts, sanitizeFileName(name))
	path := filepath.Join("data", "screenshots", fileName)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		logger.Warn(fmt.Sprint("Ошибка создания каталога скриншотов ", err))
		return
	}
	if err := os.WriteFile(path, buf, 0644); err != nil {
		logger.Warn(fmt.Sprint("Ошибка записи скриншота ", err))
	} else {
		logger.Debug(fmt.Sprint("Скриншот сохранён ", path))
	}
}

func sanitizeFileName(name string) string {
	name = strings.ReplaceAll(name, "https://", "")
	name = strings.ReplaceAll(name, "http://", "")
	name = strings.ReplaceAll(name, "/", "_")
	name = strings.ReplaceAll(name, "?", "_")
	name = strings.ReplaceAll(name, "&", "_")
	return name
}
