package storage

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"parser/shared/logger"
	"regexp"
	"sort"
	"strings"

	"github.com/lib/pq"
)

type DBStorage struct {
	Db *sql.DB
}

var identRe = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

func isSafeIdent(s string) bool { return identRe.MatchString(s) }

// quoteIdent безопасно заключает SQL-идентификаторы в кавычки.
func quoteIdent(s string) (string, error) {
	s = strings.TrimSpace(s)
	if !isSafeIdent(s) {
		return "", fmt.Errorf("unsafe identifier: %q", s)
	}
	return pq.QuoteIdentifier(s), nil
}

func normalizeJSONParam(v any) (any, error) {
	switch t := v.(type) {
	case nil:
		return "{}", nil
	case string:
		s := strings.TrimSpace(t)
		if s == "" {
			return "{}", nil
		}
		if !json.Valid([]byte(s)) {
			return nil, fmt.Errorf("invalid json: %q", s)
		}
		return s, nil
	default:
		b, err := json.Marshal(t)
		if err != nil {
			return nil, err
		}
		return string(b), nil
	}
}

func (s *DBStorage) InitDB() error {
	db, err := OpenDB()
	if err != nil {
		return fmt.Errorf("DBStorage.InitDB: %w", err)
	}
	s.Db = db
	return nil
}

func NewDBStorage(db *sql.DB) *DBStorage {
	return &DBStorage{Db: db}
}

// QueryRows выполняет SELECT запрос и возвращает строки
func (s *DBStorage) QueryRows(query string, args ...interface{}) ([]map[string]interface{}, []string, error) {
	rows, err := s.Db.Query(query, args...)
	if err != nil {
		return nil, nil, fmt.Errorf("DBStorage.QueryRows: query=%q: %w", query, err)
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, nil, fmt.Errorf("DBStorage.QueryRows: columns: %w", err)
	}

	var results []map[string]interface{}
	for rows.Next() {
		values := make([]interface{}, len(columns))
		pointers := make([]interface{}, len(columns))
		for i := range values {
			pointers[i] = &values[i]
		}

		if err := rows.Scan(pointers...); err != nil {
			return nil, nil, fmt.Errorf("DBStorage.QueryRows: scan: %w", err)
		}

		rowMap := make(map[string]interface{}, len(columns))
		for i, colName := range columns {
			if b, ok := values[i].([]byte); ok {
				rowMap[colName] = string(b)
			} else {
				rowMap[colName] = values[i]
			}
		}
		results = append(results, rowMap)
	}

	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("DBStorage.QueryRows: rows iteration: %w", err)
	}

	return results, columns, nil
}

// ExecQuery выполняет INSERT, UPDATE, DELETE
func (s *DBStorage) ExecQuery(query string, args ...interface{}) error {
	_, err := s.Db.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("DBStorage.ExecQuery: query=%q: %w", query, err)
	}
	return nil
}

// TableExists проверяет существование таблицы в схеме public по имени
func (s *DBStorage) TableExists(table string) (bool, error) {
	if _, err := quoteIdent(table); err != nil {
		return false, err
	}

	const q = `
        select exists (
            select 1
            from information_schema.tables
            where table_schema='public' and table_name=$1
        )`

	var exists bool
	if err := s.Db.QueryRow(q, table).Scan(&exists); err != nil {
		return false, fmt.Errorf("DBStorage.TableExists: %w", err)
	}
	return exists, nil
}

// GetTableColumns возвращает список колонок таблицы в порядке схемы
func (s *DBStorage) GetTableColumns(table string) ([]string, error) {
	table = strings.TrimSpace(table)
	if table == "" {
		return nil, fmt.Errorf("DBStorage.GetTableColumns: empty table")
	}

	const q = `
		SELECT column_name
		FROM information_schema.columns
		WHERE table_schema='public' AND table_name=$1
		ORDER BY ordinal_position`
	rows, err := s.Db.Query(q, table)
	if err != nil {
		return nil, fmt.Errorf("DBStorage.GetTableColumns(table=%s): %w", table, err)
	}
	defer rows.Close()

	var cols []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, fmt.Errorf("DBStorage.GetTableColumns(table=%s): scan: %w", table, err)
		}
		cols = append(cols, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("DBStorage.GetTableColumns(table=%s): rows: %w", table, err)
	}
	return cols, nil
}

// GetPrimaryKeyColumn возвращает имя первой колонки primary key
func (s *DBStorage) GetPrimaryKeyColumn(table string) (string, error) {
	table = strings.TrimSpace(table)
	if table == "" {
		return "", fmt.Errorf("DBStorage.GetPrimaryKeyColumn: empty table")
	}

	const q = `
		SELECT kcu.column_name
		FROM information_schema.table_constraints tc
		JOIN information_schema.key_column_usage kcu
		  ON tc.constraint_name = kcu.constraint_name
		 AND tc.table_schema = kcu.table_schema
		WHERE tc.table_schema='public'
		  AND tc.table_name=$1
		  AND tc.constraint_type='PRIMARY KEY'
		ORDER BY kcu.ordinal_position
		LIMIT 1`

	var col string
	err := s.Db.QueryRow(q, table).Scan(&col)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("DBStorage.GetPrimaryKeyColumn(table=%s): %w", table, err)
	}
	return col, nil
}

// GetTableDataByName получает данные из указанной таблицы
func (s *DBStorage) GetTableDataByName(table string, limit, offset int) ([]map[string]any, error) {
	data, _, err := s.GetTableDataByNameWithColumns(table, limit, offset)
	return data, err
}

// GetTableDataByNameWithColumns получает данные таблицы и список колонок в корректном порядке.
func (s *DBStorage) GetTableDataByNameWithColumns(table string, limit, offset int) ([]map[string]any, []string, error) {
	tq, err := quoteIdent(table)
	if err != nil {
		return nil, nil, err
	}
	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	cols, err := s.GetTableColumns(table)
	if err != nil {
		return nil, nil, err
	}
	if len(cols) == 0 {
		return []map[string]any{}, []string{}, nil
	}

	colQuoted := make([]string, 0, len(cols))
	for _, c := range cols {
		cq, err := quoteIdent(c)
		if err != nil {
			return nil, nil, err
		}
		colQuoted = append(colQuoted, cq)
	}

	q := fmt.Sprintf(`select %s from %s limit $1 offset $2`, strings.Join(colQuoted, ", "), tq)
	rows, _, err := s.QueryRows(q, limit, offset)
	if err != nil {
		return nil, nil, err
	}

	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, r)
	}

	return out, cols, nil
}

// FilterTableDataWithColumns выполняет select по таблице с where column=$N, возвращает данные и колонки.
func (s *DBStorage) FilterTableDataWithColumns(table string, filters map[string]any, limit, offset int) ([]map[string]any, []string, error) {
	tq, err := quoteIdent(table)
	if err != nil {
		return nil, nil, err
	}
	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	cols, err := s.GetTableColumns(table)
	if err != nil {
		return nil, nil, err
	}
	if len(cols) == 0 {
		return []map[string]any{}, []string{}, nil
	}

	colQuoted := make([]string, 0, len(cols))
	for _, c := range cols {
		cq, err := quoteIdent(c)
		if err != nil {
			return nil, nil, err
		}
		colQuoted = append(colQuoted, cq)
	}

	keys := make([]string, 0, len(filters))
	for k := range filters {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	where := make([]string, 0, len(keys))
	args := make([]any, 0, len(keys)+2)

	for _, k := range keys {
		cq, err := quoteIdent(k)
		if err != nil {
			return nil, nil, err
		}
		args = append(args, filters[k])
		where = append(where, fmt.Sprintf(`%s=$%d`, cq, len(args)))
	}

	args = append(args, limit, offset)

	q := fmt.Sprintf(`select %s from %s`, strings.Join(colQuoted, ", "), tq)
	if len(where) > 0 {
		q += ` where ` + strings.Join(where, " and ")
	}
	q += fmt.Sprintf(` limit $%d offset $%d`, len(args)-1, len(args))

	rows, _, err := s.QueryRows(q, args...)
	if err != nil {
		return nil, nil, err
	}

	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, r)
	}
	return out, cols, nil
}

// FilterTableData выполняет select * из таблицы с фильтрами вида column=$N
func (s *DBStorage) FilterTableData(table string, filters map[string]any, limit, offset int) ([]map[string]any, error) {
	data, _, err := s.FilterTableDataWithColumns(table, filters, limit, offset)
	return data, err
}

// AddTableRecordRow добавляет запись в таблицу и возвращает вставленную строку
func (s *DBStorage) AddTableRecordRow(table string, payload map[string]any) (map[string]any, error) {
	if len(payload) == 0 {
		return nil, fmt.Errorf("empty payload")
	}

	tq, err := quoteIdent(table)
	if err != nil {
		return nil, err
	}

	keys := make([]string, 0, len(payload))
	for k := range payload {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	cols := make([]string, 0, len(keys))
	args := make([]any, 0, len(keys))
	ph := make([]string, 0, len(keys))

	for i, k := range keys {
		cq, err := quoteIdent(k)
		if err != nil {
			return nil, err
		}
		cols = append(cols, cq)
		args = append(args, payload[k])
		ph = append(ph, fmt.Sprintf("$%d", i+1))
	}

	q := fmt.Sprintf(`insert into %s (%s) values (%s) returning *`, tq, strings.Join(cols, ", "), strings.Join(ph, ", "))
	rows, _, err := s.QueryRows(q, args...)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("insert returned no rows")
	}
	return rows[0], nil
}

// UpdateTableRecordRow обновляет запись по id и возвращает обновлённую строку
func (s *DBStorage) UpdateTableRecordRow(table string, id string, payload map[string]any) (map[string]any, error) {
	tq, err := quoteIdent(table)
	if err != nil {
		return nil, err
	}
	if len(payload) == 0 {
		return nil, fmt.Errorf("empty payload")
	}

	keys := make([]string, 0, len(payload))
	for k := range payload {
		if k == "id" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if len(keys) == 0 {
		return nil, fmt.Errorf("nothing to update")
	}

	set := make([]string, 0, len(keys))
	args := make([]any, 0, len(keys)+1)
	args = append(args, id)

	for i, k := range keys {
		cq, err := quoteIdent(k)
		if err != nil {
			return nil, err
		}
		set = append(set, fmt.Sprintf(`%s=$%d`, cq, i+2))
		args = append(args, payload[k])
	}

	idCol := pq.QuoteIdentifier("id")
	q := fmt.Sprintf(`update %s set %s where %s=$1 returning *`, tq, strings.Join(set, ", "), idCol)

	rows, _, err := s.QueryRows(q, args...)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, sql.ErrNoRows
	}
	return rows[0], nil
}

// DeleteTableRecordByID удаляет запись по id
func (s *DBStorage) DeleteTableRecordByID(table string, id string) error {
	tq, err := quoteIdent(table)
	if err != nil {
		return err
	}
	idCol := pq.QuoteIdentifier("id")
	q := fmt.Sprintf(`delete from %s where %s=$1`, tq, idCol)

	res, err := s.Db.Exec(q, id)
	if err != nil {
		return err
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// GetTableData получает данные из таблицы с сохранением порядка колонок
func (s *DBStorage) GetTableData(query string) ([]map[string]interface{}, []string, error) {
	return s.QueryRows(query)
}

// GetTables возвращает список таблиц
func (s *DBStorage) GetTables() ([]string, error) {
	query := "SELECT tablename FROM pg_catalog.pg_tables WHERE schemaname = 'public' ORDER BY tablename"

	rows, columns, err := s.QueryRows(query)
	if err != nil {
		return nil, err
	}

	if len(columns) == 0 {
		return nil, fmt.Errorf("не удалось получить список таблиц")
	}

	var tables []string
	for _, row := range rows {
		if tableName, ok := row[columns[0]].(string); ok {
			tables = append(tables, tableName)
		}
	}

	return tables, nil
}

// GetEngineCode получает код двигателя по идентификатору
func (s *DBStorage) GetEngineCode(source string) (string, error) {
	query := "SELECT DISTINCT engine_code FROM engines_bmw WHERE identification = $1"
	rows, err := s.Db.Query(query, source)
	if err != nil {
		return "", fmt.Errorf("DBStorage.GetEngineCode: query: %w", err)
	}
	defer rows.Close()

	var engineCodes []string
	for rows.Next() {
		var engineCode string
		if err := rows.Scan(&engineCode); err != nil {
			return "", fmt.Errorf("DBStorage.GetEngineCode: scan: %w", err)
		}
		engineCodes = append(engineCodes, engineCode)
	}
	if err := rows.Err(); err != nil {
		return "", fmt.Errorf("DBStorage.GetEngineCode: rows iteration: %w", err)
	}

	return strings.Join(engineCodes, " "), nil
}

//===============   Settings  =========================

// SaveSiteSettings сохраняет настройки
func (s *DBStorage) SaveSiteSettings(site Site, periods []RequestPeriod, requests []SiteRequest, patterns []Pattern) (int, error) {
	var siteID int
	err := s.execInTransaction(func(tx *sql.Tx) error {
		var err error

		if siteID, err = s.insertSiteName(tx, site); err != nil {
			return fmt.Errorf("insertSiteName: %w", err)
		}

		if err := s.insertRequestPeriods(tx, siteID, periods); err != nil {
			return fmt.Errorf("insertRequestPeriods: %w", err)
		}

		if err := s.insertSiteRequests(tx, siteID, requests); err != nil {
			return fmt.Errorf("insertSiteRequests: %w", err)
		}

		for _, pattern := range patterns {
			patternID, err := s.insertPattern(tx, siteID, pattern)
			if err != nil {
				return fmt.Errorf("insertPattern: %w", err)
			}
			if err := s.ProcessPatternCommands(tx, pattern, patternID); err != nil {
				return fmt.Errorf("ProcessPatternCommands: %w", err)
			}
		}
		return nil
	})

	if err != nil {
		return 0, fmt.Errorf("DBStorage.SaveSiteSettings(site=%s): %w", site.SiteName, err)
	}

	return siteID, nil
}

func (s *DBStorage) execInTransaction(fn func(tx *sql.Tx) error) (err error) {
	tx, err := s.Db.Begin()
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	if err = fn(tx); err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

// -------------------- ВСТАВКИ --------------------

func (s *DBStorage) insertSiteName(tx *sql.Tx, site Site) (int, error) {
	var siteID int
	err := tx.QueryRow(
		"INSERT INTO settings_site_name (site_name, headless) VALUES ($1, $2) RETURNING id",
		site.SiteName, site.Headless,
	).Scan(&siteID)

	if err != nil {
		return 0, fmt.Errorf("вставка site_name: %w", err)
	}
	return siteID, nil
}

func (s *DBStorage) insertRequestPeriods(tx *sql.Tx, siteID int, periods []RequestPeriod) error {
	for _, rp := range periods {
		_, err := tx.Exec(
			`INSERT INTO settings_request_period (site_name_id, "from", "to") VALUES ($1, $2, $3)`,
			siteID, rp.From, rp.To,
		)
		if err != nil {
			return fmt.Errorf("вставка request_period: %w", err)
		}
	}
	return nil
}

func (s *DBStorage) insertSiteRequests(tx *sql.Tx, siteID int, requests []SiteRequest) error {
	for _, r := range requests {
		_, err := tx.Exec(
			`INSERT INTO settings_site_request (site_name_id, name, value, depth) VALUES ($1, $2, $3, $4)`,
			siteID, r.Name, r.Value, r.Depth,
		)
		if err != nil {
			return fmt.Errorf("вставка site_request: %w", err)
		}
	}
	return nil
}

func (s *DBStorage) insertPattern(tx *sql.Tx, siteID int, pattern Pattern) (int, error) {
	var patternID int
	err := tx.QueryRow(
		`INSERT INTO settings_patterns (site_name_id, name, value, depth) VALUES ($1, $2, $3, $4) RETURNING id`,
		siteID, pattern.Name, pattern.Value, pattern.Depth,
	).Scan(&patternID)

	if err != nil {
		return 0, fmt.Errorf("вставка pattern: %w", err)
	}
	return patternID, nil
}

// -------------------- ОБРАБОТКА КОМАНД --------------------

func (p *DBStorage) ProcessPatternCommands(tx *sql.Tx, pattern Pattern, patternID int) error {
	for order, command := range pattern.Commands {
		if err := p.processCommand(tx, command, patternID, order); err != nil {
			return err
		}
	}
	return nil
}

func (p *DBStorage) processCommand(tx *sql.Tx, command interface{}, patternID, order int) error {
	// Преобразуем команду к карте
	cmdMap, ok := command.(map[string]interface{})
	if !ok {
		return fmt.Errorf("неверный формат команды")
	}

	// Получаем имя команды
	var commandName string
	for key := range cmdMap {
		commandName = key
		break
	}
	if commandName == "" {
		return fmt.Errorf("команда без имени")
	}

	// Получаем ID команды и имя таблицы для параметров
	var commandDBID int
	var forTableName string
	err := tx.QueryRow(
		"SELECT id, for_table_name FROM commands WHERE name = $1",
		commandName,
	).Scan(&commandDBID, &forTableName)
	if err != nil {
		logger.ErrorMsg("processCommand: command lookup failed ("+commandName+")", err)
		return fmt.Errorf("поиск команды '%s': %w", commandName, err)
	}
	if strings.TrimSpace(forTableName) == "" {
		return fmt.Errorf("processCommand: empty for_table_name for command=%s", commandName)
	}

	// Вставляем в commands_pattern
	var orderIndex int
	err = tx.QueryRow(
		"INSERT INTO commands_pattern (pattern_name_id, commands_id, order_index) VALUES ($1, $2, $3) RETURNING order_index",
		patternID, commandDBID, order,
	).Scan(&orderIndex)
	if err != nil {
		logger.ErrorMsg("processCommand: insert commands_pattern failed ("+commandName+")", err)
		return fmt.Errorf("вставка в commands_pattern: %w", err)
	}

	tq, err := quoteIdent(forTableName)
	if err != nil {
		return fmt.Errorf("processCommand: unsafe for_table_name=%q: %w", forTableName, err)
	}

	// Вставляем параметры команды
	for _, cmdData := range cmdMap {
		dataMap, exists := cmdData.(map[string]interface{})
		if !exists {
			continue
		}

		colQuoted := []string{pq.QuoteIdentifier("pattern_name_id"), pq.QuoteIdentifier("order_index_id")}
		values := []interface{}{patternID, orderIndex}
		placeholders := []string{"$1", "$2"}

		// детерминированный порядок ключей + экранирование имён столбцов
		keys := make([]string, 0, len(dataMap))
		for k := range dataMap {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		i := 3
		for _, k := range keys {
			cq, err := quoteIdent(k)
			if err != nil {
				return fmt.Errorf("processCommand: unsafe column=%q: %w", k, err)
			}
			colQuoted = append(colQuoted, cq)
			val := dataMap[k]

			if k == "jsonb" || k == "json" {
				vv, err := normalizeJSONParam(val)
				if err != nil {
					return fmt.Errorf("processCommand: %s.%s: %w", forTableName, k, err)
				}
				val = vv
			}

			values = append(values, val)
			placeholders = append(placeholders, fmt.Sprintf("$%d", i))
			i++
		}

		query := fmt.Sprintf(
			"INSERT INTO %s (%s) VALUES (%s)",
			tq,
			strings.Join(colQuoted, ", "),
			strings.Join(placeholders, ", "),
		)

		_, err := tx.Exec(query, values...)
		if err != nil {
			logger.ErrorMsg("processCommand: insert params failed ("+commandName+" -> "+forTableName+")", err)
			return fmt.Errorf("вставка параметров в %s: %w", forTableName, err)
		}
	}

	return nil
}

// GetSites возвращает список всех сайтов
func (s *DBStorage) GetSites() ([]Site, error) {
	sites := []Site{}
	rows, err := s.Db.Query("SELECT id, site_name FROM settings_site_name")
	if err != nil {
		return nil, fmt.Errorf("DBStorage.GetSites: query: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var site Site
		if err := rows.Scan(&site.ID, &site.SiteName); err != nil {
			return nil, fmt.Errorf("DBStorage.GetSites: scan: %w", err)
		}
		sites = append(sites, site)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("DBStorage.GetSites: rows iteration: %w", err)
	}

	return sites, nil
}

// GetSiteHeadlessMode возвращает значение headless для сайта
func (s *DBStorage) GetSiteHeadlessMode(siteID int) (bool, error) {
	var headless bool
	err := s.Db.QueryRow(
		"SELECT headless FROM settings_site_name WHERE id = $1",
		siteID,
	).Scan(&headless)

	if err != nil {
		if err == sql.ErrNoRows {
			return false, fmt.Errorf("сайт с ID %d не найден", siteID)
		}
		return false, fmt.Errorf("ошибка получения headless режима: %w", err)
	}

	return headless, nil
}

// GetSites возвращает список всех марок
func (s *DBStorage) GetBrands() ([]Brand, error) {
	brands := []Brand{}
	rows, err := s.Db.Query("SELECT id, brand FROM settings_brands")
	if err != nil {
		return nil, fmt.Errorf("DBStorage.GetBrands: query: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var brand Brand
		if err := rows.Scan(&brand.ID, &brand.Brand); err != nil {
			return nil, fmt.Errorf("DBStorage.GetBrands: scan: %w", err)
		}
		brands = append(brands, brand)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("DBStorage.GetBrands: rows iteration: %w", err)
	}

	return brands, nil
}

// GetBrandNames получает названия брендов по их идентификаторам
func (s *DBStorage) GetBrandNames(brandIDs []int) (map[int]string, error) {
	if len(brandIDs) == 0 {
		return nil, nil
	}

	placeholders := make([]string, len(brandIDs))
	args := make([]interface{}, len(brandIDs))
	for i, id := range brandIDs {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}

	query := fmt.Sprintf(
		"SELECT id, brand FROM settings_brands WHERE id IN (%s)",
		strings.Join(placeholders, ","),
	)

	rows, err := s.Db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("ошибка запроса брендов: %w", err)
	}
	defer rows.Close()

	result := make(map[int]string)
	for rows.Next() {
		var id int
		var brand string
		if err := rows.Scan(&id, &brand); err != nil {
			return nil, fmt.Errorf("ошибка сканирования бренда: %w", err)
		}
		result[id] = brand
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка обработки результатов: %w", err)
	}

	return result, nil
}

// GetSiteSettings возвращает данные сайта и связанные настройки
func (s *DBStorage) GetSiteSettings(siteID int) (map[string]interface{}, error) {
	result := make(map[string]interface{})

	siteQuery := "SELECT id, site_name FROM settings_site_name WHERE id = $1"
	siteRow, _, err := s.QueryRows(siteQuery, siteID)
	if err != nil {
		return nil, fmt.Errorf("DBStorage.GetSiteSettings(siteID=%d): site query: %w", siteID, err)
	}
	if len(siteRow) == 0 {
		return nil, fmt.Errorf("сайт с ID %d не найден", siteID)
	}
	result["site"] = siteRow[0]

	periodQuery := `SELECT id, "from", "to" FROM settings_request_period WHERE site_name_id = $1`
	periods, _, err := s.QueryRows(periodQuery, siteID)
	if err != nil {
		return nil, fmt.Errorf("DBStorage.GetSiteSettings(siteID=%d): request_period: %w", siteID, err)
	}
	result["request_period"] = periods

	requestQuery := "SELECT id, name, value, depth FROM settings_site_request WHERE site_name_id = $1"
	requests, _, err := s.QueryRows(requestQuery, siteID)
	if err != nil {
		return nil, fmt.Errorf("DBStorage.GetSiteSettings(siteID=%d): site_requests: %w", siteID, err)
	}
	result["site_requests"] = requests

	patternQuery := "SELECT id, name, value, depth FROM settings_patterns WHERE site_name_id = $1"
	patterns, _, err := s.QueryRows(patternQuery, siteID)
	if err != nil {
		return nil, fmt.Errorf("DBStorage.GetSiteSettings(siteID=%d): patterns: %w", siteID, err)
	}
	result["patterns"] = patterns

	for i, pattern := range patterns {
		patternID := pattern["id"].(int64)

		commandsQuery := "SELECT commands_id, order_index FROM commands_pattern WHERE pattern_name_id = $1 ORDER BY order_index ASC"
		commands, _, err := s.QueryRows(commandsQuery, patternID)
		if err != nil {
			return nil, fmt.Errorf("DBStorage.GetSiteSettings(siteID=%d): commands_pattern: %w", siteID, err)
		}

		var patternCommands []map[string]interface{}

		for _, command := range commands {
			commandID := command["commands_id"].(int64)
			orderIndex := command["order_index"].(int64)

			commandTypeQuery := "SELECT name, for_table_name FROM commands WHERE id = $1"
			commandTypeRow, _, err := s.QueryRows(commandTypeQuery, commandID)
			if err != nil {
				return nil, fmt.Errorf("DBStorage.GetSiteSettings(siteID=%d): command type: %w", siteID, err)
			}
			if len(commandTypeRow) == 0 {
				continue
			}

			commandType := commandTypeRow[0]["name"].(string)
			tableName := commandTypeRow[0]["for_table_name"].(string)
			if strings.TrimSpace(tableName) == "" {
				continue
			}

			tq, err := quoteIdent(tableName)
			if err != nil {
				return nil, fmt.Errorf("DBStorage.GetSiteSettings: unsafe table=%q: %w", tableName, err)
			}

			commandDataQuery := fmt.Sprintf(
				"SELECT * FROM %s WHERE pattern_name_id = $1 AND order_index_id = $2",
				tq,
			)
			commandData, _, err := s.QueryRows(commandDataQuery, patternID, orderIndex)
			if err != nil {
				return nil, fmt.Errorf("DBStorage.GetSiteSettings(siteID=%d): command data: %w", siteID, err)
			}

			for _, cmd := range commandData {
				cmd["command_type"] = commandType
				patternCommands = append(patternCommands, cmd)
			}
		}

		patterns[i]["commands"] = patternCommands
	}

	return result, nil
}

// UpdateSite обновляет настройки "сайта"
func (s *DBStorage) UpdateSite(site Site, requestPeriods []RequestPeriod, siteRequests []SiteRequest, patterns []Pattern) error {
	tx, err := s.Db.Begin()
	if err != nil {
		return fmt.Errorf("DBStorage.UpdateSite: begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(
		`UPDATE settings_site_name SET site_name = $1, headless = $2 WHERE id = $3`,
		site.SiteName, site.Headless, site.ID,
	); err != nil {
		return fmt.Errorf("DBStorage.UpdateSite: update settings_site_name: %w", err)
	}

	// Обновление данных в таблице settings_request_period
	for _, rp := range requestPeriods {
		query := `UPDATE settings_request_period SET "from" = $1, "to" = $2 WHERE site_name_id = $3`
		if _, err := tx.Exec(query, rp.From, rp.To, site.ID); err != nil {
			return fmt.Errorf("DBStorage.UpdateSite: update request_period: %w", err)
		}
	}

	// Обновление данных в таблице settings_site_request
	for _, sr := range siteRequests {
		query := `UPDATE settings_site_request SET name = $1, value = $2, depth = $3 WHERE site_name_id = $4 AND id = $5`
		if _, err := tx.Exec(query, sr.Name, sr.Value, sr.Depth, sr.SiteNameID, sr.ID); err != nil {
			return fmt.Errorf("DBStorage.UpdateSite: update site_request id=%d: %w", sr.ID, err)
		}
	}

	// Обновление или добавление команды
	for _, p := range patterns {
		if len(p.Commands) == 0 {
			continue
		}

		for order, command := range p.Commands {
			// Приводим команду к map[string]interface{} и извлекаем данные
			cmdMap, ok := command.(map[string]interface{})
			if !ok {
				return fmt.Errorf("DBStorage.UpdateSite: invalid command format (pattern_id=%d, order=%d)", p.ID, order)
			}

			// Извлекаем тип команды
			var commandType string
			var commandData map[string]interface{}
			for key, value := range cmdMap {
				commandType = key
				commandData, ok = value.(map[string]interface{})
				if !ok {
					return fmt.Errorf("DBStorage.UpdateSite: invalid command data format (pattern_id=%d, order=%d, type=%s)", p.ID, order, commandType)
				}
				break
			}

			if commandType == "" {
				return fmt.Errorf("DBStorage.UpdateSite: empty command type (pattern_id=%d, order=%d)", p.ID, order)
			}

			// Получаем информацию о команде из таблицы commands
			var commandDBID int
			var forTableName string
			err := tx.QueryRow("SELECT id, for_table_name FROM commands WHERE name = $1", commandType).Scan(&commandDBID, &forTableName)
			if err != nil {
				return fmt.Errorf("DBStorage.UpdateSite: select command '%s': %w", commandType, err)
			}
			if strings.TrimSpace(forTableName) == "" {
				return fmt.Errorf("DBStorage.UpdateSite: empty for_table_name for command=%s", commandType)
			}

			tq, err := quoteIdent(forTableName)
			if err != nil {
				return fmt.Errorf("DBStorage.UpdateSite: unsafe for_table_name=%q: %w", forTableName, err)
			}

			var exists bool
			checkQuery := fmt.Sprintf("SELECT EXISTS (SELECT 1 FROM %s WHERE pattern_name_id = $1 AND order_index_id = $2)", tq)
			err = tx.QueryRow(checkQuery, p.ID, order).Scan(&exists)
			if err != nil {
				return fmt.Errorf("DBStorage.UpdateSite: exists in %s: %w", forTableName, err)
			}

			// Проверяем, есть ли уже связь паттерна и команды в commands_pattern
			var existsInPattern bool
			err = tx.QueryRow(
				"SELECT EXISTS (SELECT 1 FROM commands_pattern WHERE pattern_name_id = $1 AND commands_id = $2 AND order_index = $3)",
				p.ID, commandDBID, order,
			).Scan(&existsInPattern)
			if err != nil {
				return fmt.Errorf("DBStorage.UpdateSite: exists in commands_pattern: %w", err)
			}

			if !existsInPattern {
				_, err = tx.Exec(
					"INSERT INTO commands_pattern (pattern_name_id, commands_id, order_index) VALUES ($1, $2, $3)",
					p.ID, commandDBID, order,
				)
				if err != nil {
					return fmt.Errorf("DBStorage.UpdateSite: insert commands_pattern: %w", err)
				}
			}

			// детерминированный порядок ключей и безопасное экранирование имён столбцов
			keys := make([]string, 0, len(commandData))
			for k := range commandData {
				keys = append(keys, k)
			}
			sort.Strings(keys)

			if exists {
				setClause := make([]string, 0, len(keys))
				values := []interface{}{p.ID, order}
				i := 3

				for _, k := range keys {
					cq, err := quoteIdent(k)
					if err != nil {
						return fmt.Errorf("DBStorage.UpdateSite: unsafe column=%q: %w", k, err)
					}
					setClause = append(setClause, fmt.Sprintf("%s = $%d", cq, i))

					val := commandData[k]
					if k == "jsonb" || k == "json" {
						val, err = normalizeJSONParam(val)
						if err != nil {
							return fmt.Errorf("DBStorage.UpdateSite: invalid %s: %w", k, err)
						}
					}
					values = append(values, val)

					i++
				}

				if len(setClause) > 0 {
					query := fmt.Sprintf(
						"UPDATE %s SET %s WHERE pattern_name_id = $1 AND order_index_id = $2",
						tq,
						strings.Join(setClause, ", "),
					)

					_, err = tx.Exec(query, values...)
					if err != nil {
						return fmt.Errorf("DBStorage.UpdateSite: update command in %s: %w", forTableName, err)
					}
				}
			} else {
				columns := []string{pq.QuoteIdentifier("pattern_name_id"), pq.QuoteIdentifier("order_index_id")}
				placeholders := []string{"$1", "$2"}
				values := []interface{}{p.ID, order}
				i := 3

				for _, k := range keys {
					cq, err := quoteIdent(k)
					if err != nil {
						return fmt.Errorf("DBStorage.UpdateSite: unsafe column=%q: %w", k, err)
					}
					columns = append(columns, cq)
					placeholders = append(placeholders, fmt.Sprintf("$%d", i))

					val := commandData[k]
					if k == "jsonb" || k == "json" {
						val, err = normalizeJSONParam(val)
						if err != nil {
							return fmt.Errorf("DBStorage.UpdateSite: invalid %s: %w", k, err)
						}
					}
					values = append(values, val)

					i++
				}

				query := fmt.Sprintf(
					"INSERT INTO %s (%s) VALUES (%s)",
					tq,
					strings.Join(columns, ", "),
					strings.Join(placeholders, ", "),
				)

				_, err = tx.Exec(query, values...)
				if err != nil {
					return fmt.Errorf("DBStorage.UpdateSite: insert command into %s: %w", forTableName, err)
				}
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("DBStorage.UpdateSite: commit transaction: %w", err)
	}

	return nil
}

// DeleteSite удаляет настройки для сайта
func (s *DBStorage) DeleteSite(siteID int) error {
	tx, err := s.Db.Begin()
	if err != nil {
		return fmt.Errorf("DBStorage.DeleteSite(siteID=%d): begin transaction: %w", siteID, err)
	}
	defer func() { _ = tx.Rollback() }()

	deleteQueries := []string{
		"DELETE FROM commands_pattern WHERE pattern_name_id IN (SELECT id FROM settings_patterns WHERE site_name_id = $1)",
		"DELETE FROM settings_command_filtering_options WHERE pattern_name_id IN (SELECT id FROM settings_patterns WHERE site_name_id = $1)",
		"DELETE FROM settings_command_parsing_rules WHERE pattern_name_id IN (SELECT id FROM settings_patterns WHERE site_name_id = $1)",
		"DELETE FROM settings_command_marker_extract WHERE pattern_name_id IN (SELECT id FROM settings_patterns WHERE site_name_id = $1)",
		"DELETE FROM settings_command_generate_requests WHERE pattern_name_id IN (SELECT id FROM settings_patterns WHERE site_name_id = $1)",
		"DELETE FROM settings_request_period WHERE site_name_id = $1",
		"DELETE FROM settings_site_request WHERE site_name_id = $1",
		"DELETE FROM settings_patterns WHERE site_name_id = $1",
		"DELETE FROM settings_site_name WHERE id = $1",
	}

	for _, query := range deleteQueries {
		if _, err := tx.Exec(query, siteID); err != nil {
			return fmt.Errorf("DBStorage.DeleteSite(siteID=%d): delete query=%q: %w", siteID, query, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("DBStorage.DeleteSite(siteID=%d): commit transaction: %w", siteID, err)
	}

	return nil
}

//===============   Params  =========================

// GetCommands получает список команд из базы данных
func (s *DBStorage) GetCommands() ([]map[string]interface{}, error) {
	query := "SELECT id, name, label FROM commands"

	rows, _, err := s.QueryRows(query)
	if err != nil {
		return nil, fmt.Errorf("DBStorage.GetCommands: %w", err)
	}

	var commands []map[string]interface{}
	for _, row := range rows {
		command := map[string]interface{}{
			"id":    row["id"],
			"name":  row["name"],
			"label": row["label"],
		}
		commands = append(commands, command)
	}

	return commands, nil
}

// GetSiteRequestsBySite получает настройки запросы для "сайта"
func (s *DBStorage) GetSiteRequestsBySite(siteID int) ([]SiteRequest, error) {
	query := "SELECT id, site_name_id, name, value, depth FROM settings_site_request WHERE site_name_id = $1"

	rows, err := s.Db.Query(query, siteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var requests []SiteRequest
	for rows.Next() {
		var r SiteRequest
		if err := rows.Scan(&r.ID, &r.SiteNameID, &r.Name, &r.Value, &r.Depth); err != nil {
			return nil, err
		}
		requests = append(requests, r)
	}

	return requests, nil
}

// GetRequestPeriod получает время для выполнения запроса.
func (s *DBStorage) GetRequestPeriod(siteID int) (RequestPeriod, error) {
	var period RequestPeriod
	query := `SELECT site_name_id, "from", "to" FROM settings_request_period WHERE site_name_id = $1`

	row := s.Db.QueryRow(query, siteID)
	err := row.Scan(&period.SiteNameID, &period.From, &period.To)
	if err != nil {
		return RequestPeriod{}, fmt.Errorf("DBStorage.GetRequestPeriod(siteID=%d): %w", siteID, err)
	}

	return period, nil
}

// GetPatternsBySiteAndDepth получает паттерн для сайта и глубины рекурсии
func (s *DBStorage) GetPatternsBySiteAndDepth(siteID int) ([]Pattern, error) {
	query := `SELECT id, site_name_id, name, value, depth
              FROM settings_patterns
              WHERE site_name_id = $1`

	rows, err := s.Db.Query(query, siteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var patterns []Pattern
	for rows.Next() {
		var pattern Pattern
		err := rows.Scan(&pattern.ID, &pattern.SiteNameID, &pattern.Name, &pattern.Value, &pattern.Depth)
		if err != nil {
			return nil, err
		}
		patterns = append(patterns, pattern)
	}

	return patterns, nil
}

// GetCommandsByPatternAndDepth получает команды для паттерна на определённой глубине
func (s *DBStorage) GetCommandsByPatternAndDepth(patternID, depth int) ([]Command, error) {
	query := `
		SELECT c.id, c.name, c.label, c.for_table_name, cp.order_index
		FROM commands_pattern cp
		JOIN commands c ON cp.commands_id = c.id
		WHERE cp.pattern_name_id = $1
		ORDER BY cp.order_index`

	rows, err := s.Db.Query(query, patternID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var commands []Command
	for rows.Next() {
		var cmd Command
		if err := rows.Scan(&cmd.ID, &cmd.Name, &cmd.Label, &cmd.ForTableName, &cmd.OrderIndex); err != nil {
			return nil, err
		}

		if strings.TrimSpace(cmd.ForTableName) == "" {
			continue
		}
		tq, err := quoteIdent(cmd.ForTableName)
		if err != nil {
			continue
		}

		var actualDepth int
		depthQuery := fmt.Sprintf(`SELECT depth FROM %s WHERE pattern_name_id = $1 AND order_index_id = $2`, tq)

		err = s.Db.QueryRow(depthQuery, patternID, cmd.OrderIndex).Scan(&actualDepth)
		if err != nil {
			continue
		}

		if actualDepth == depth {
			commands = append(commands, cmd)
		}
	}

	return commands, nil
}

// GetCommandParams получает настройки для соответствующей команды
func (db *DBStorage) GetCommandParams(table string, patternID, orderIndex, currentDepth int) (map[string]interface{}, bool, error) {
	result := make(map[string]interface{})

	table = strings.TrimSpace(table)
	if table == "" {
		return nil, false, fmt.Errorf("DBStorage.GetCommandParams: empty table")
	}

	queryColumns := `
		SELECT column_name
		FROM information_schema.columns
		WHERE table_schema='public' AND table_name=$1
		ORDER BY ordinal_position
	`
	rows, err := db.Db.Query(queryColumns, table)
	if err != nil {
		return nil, false, fmt.Errorf("DBStorage.GetCommandParams(table=%s): columns query: %w", table, err)
	}
	defer rows.Close()

	var columns []string
	for rows.Next() {
		var columnName string
		if err := rows.Scan(&columnName); err != nil {
			return nil, false, fmt.Errorf("DBStorage.GetCommandParams(table=%s): scan column name: %w", table, err)
		}
		columns = append(columns, columnName)
	}
	if err := rows.Err(); err != nil {
		return nil, false, fmt.Errorf("DBStorage.GetCommandParams(table=%s): columns rows iteration: %w", table, err)
	}

	if len(columns) == 0 {
		return nil, false, nil
	}

	tq, err := quoteIdent(table)
	if err != nil {
		return nil, false, fmt.Errorf("DBStorage.GetCommandParams(table=%s): unsafe table: %w", table, err)
	}

	colQuoted := make([]string, 0, len(columns))
	for _, c := range columns {
		cq, err := quoteIdent(c)
		if err != nil {
			return nil, false, fmt.Errorf("DBStorage.GetCommandParams(table=%s): unsafe column=%q: %w", table, c, err)
		}
		colQuoted = append(colQuoted, cq)
	}

	query := fmt.Sprintf(
		`SELECT %s FROM %s WHERE pattern_name_id = $1 AND order_index_id = $2`,
		strings.Join(colQuoted, ", "),
		tq,
	)
	row := db.Db.QueryRow(query, patternID, orderIndex)

	values := make([]interface{}, len(columns))
	for i := range values {
		values[i] = new(interface{})
	}

	if err := row.Scan(values...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("DBStorage.GetCommandParams(table=%s): scan row: %w", table, err)
	}

	for i, col := range columns {
		result[col] = *(values[i].(*interface{}))
	}

	if v, ok := result["depth"]; ok {
		if d, ok := v.(int64); ok && int(d) == currentDepth {
			return result, true, nil
		}
	}

	return nil, false, nil
}

// GetCommandsPattern получает все строки связи паттерна с указанной командой
func (s *DBStorage) GetCommandsPattern(patternID, cmdID int) ([]CommandsPattern, error) {
	query := `
		SELECT id, pattern_name_id, commands_id, order_index
		FROM commands_pattern
		WHERE pattern_name_id = $1 AND commands_id = $2
		ORDER BY order_index`

	rows, err := s.Db.Query(query, patternID, cmdID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var commandsPattern []CommandsPattern
	for rows.Next() {
		var cp CommandsPattern

		if err := rows.Scan(&cp.ID, &cp.PatternNameID, &cp.CommandID, &cp.OrderIndex); err != nil {
			return nil, err
		}

		commandsPattern = append(commandsPattern, cp)
	}

	return commandsPattern, nil
}

// GetCommandPattern получает одну строку связи паттерна с командой
func (s *DBStorage) GetCommandPattern(patternID, cmdID int) (*CommandsPattern, error) {
	query := `SELECT id, pattern_name_id, commands_id, order_index
              FROM commands_pattern
              WHERE pattern_name_id = $1 AND commands_id = $2 ORDER BY order_index ASC`

	row := s.Db.QueryRow(query, patternID, cmdID)

	var cp CommandsPattern
	err := row.Scan(&cp.ID, &cp.PatternNameID, &cp.CommandID, &cp.OrderIndex)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &cp, nil
}
