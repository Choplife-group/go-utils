package library

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/choplife-group/go-utils/models"
)

func PaginateDataWithContextWithDbConn(ctx context.Context, db *sql.Conn, paginator models.Paginator) models.Pagination {

	search := paginator.VueTable
	joins := paginator.Joins
	fields := paginator.Fields
	orWhere := paginator.OrWhere
	having := paginator.Having
	groupBy := paginator.GroupBy
	params := paginator.Params
	tableName := paginator.TableName
	primaryKey := paginator.PrimaryKey

	dialect := paginator.Dialect
	if dialect == "" {

		dialect = "mysql"

	}

	isDebug, _ := strconv.ParseInt(os.Getenv("DEBUG"), 10, 64)

	perPage := int(search.PerPage)
	page := int(search.Page)

	joinQuery := strings.Join(joins[:], " ")
	field := strings.Join(fields[:], ",")

	whereQuery := func() string {

		if len(orWhere) > 0 {

			return strings.Join(orWhere[:], " AND ")
		}

		return "1"
	}

	havingQuery := func() string {

		if len(having) > 0 {

			return fmt.Sprintf("HAVING %s", strings.Join(having[:], " AND "))
		}

		return ""
	}

	group := func() string {

		if len(groupBy) > 0 {

			return fmt.Sprintf("GROUP BY %s", strings.Join(groupBy[:], " , "))

		}

		return ""
	}

	// build order by query
	sortAllowList := paginator.SortableColumns
	if len(sortAllowList) == 0 {
		sortAllowList = fields
	}

	allowedCols := make(map[string]struct{}, len(sortAllowList))
	for _, c := range sortAllowList {
		allowedCols[strings.ToLower(strings.TrimSpace(c))] = struct{}{}
	}

	orderBy := ""

	if len(search.Sort) > 0 {
		var orders []string

		for _, p := range strings.Split(search.Sort, ",") {
			sortParams := strings.Split(p, "|")
			if len(sortParams) != 2 {
				continue
			}

			col := strings.TrimSpace(sortParams[0])
			if _, ok := allowedCols[strings.ToLower(col)]; !ok {
				continue
			}

			dir := "ASC"
			if strings.EqualFold(strings.TrimSpace(sortParams[1]), "desc") {
				dir = "DESC"
			}

			orders = append(orders, fmt.Sprintf("%s %s", col, dir))
		}

		if len(orders) > 0 {
			orderBy = "ORDER BY " + strings.Join(orders, ",")
		}
	}

	countQuery := buildCountQuery(primaryKey, tableName, joinQuery, whereQuery(), group(), havingQuery(), "")

	total := 0

	dbUtil := Db{DBConn: db, Context: ctx, Dialect: dialect}

	dbUtil.SetQuery(countQuery)
	dbUtil.SetParams(params...)

	if isDebug != 0 {

		log.Printf("Count Query | %s", countQuery)
		log.Printf("Params | %v", params...)

	}

	err := dbUtil.FetchOneWithContext().Scan(&total)
	if err != nil {

		log.Printf("got error retrieving total number of records %s ", err.Error())
		return models.Pagination{}
	}

	// calculate offset
	lastPage := CalculateTotalPages(total, perPage)

	currentPage := page - 1
	if currentPage < 0 {
		currentPage = 0
	}

	if lastPage > 0 && currentPage >= lastPage {
		currentPage = lastPage - 1
	}

	offset := currentPage * perPage
	from := offset + 1
	currentPage++

	var limit string

	if dialect == "postgres" {

		limit = fmt.Sprintf("LIMIT %d OFFSET %d", perPage, offset)

	} else {

		limit = fmt.Sprintf("LIMIT %d,%d", offset, perPage)

	}

	sqlQuery := fmt.Sprintf("SELECT %s FROM %s %s WHERE %s %s %s %s %s", field, tableName, joinQuery, whereQuery(), group(), havingQuery(), orderBy, limit)

	if isDebug != 0 {

		log.Printf("Data Query | %s", sqlQuery)

	}

	var resp models.Pagination

	dbUtil.SetQuery(sqlQuery)

	rows, err := dbUtil.FetchWithContext()
	if err != nil {

		log.Printf("error pulling vuetable data %s", err.Error())

		resp.Total = total
		resp.PerPage = perPage
		resp.CurrentPage = currentPage
		resp.LastPage = lastPage
		resp.From = from
		resp.To = 0
		resp.Data = make(map[string]interface{})

		return resp

	}

	defer rows.Close()

	data := paginator.Results(rows)
	resp.Total = total
	resp.PerPage = perPage
	resp.CurrentPage = currentPage
	resp.LastPage = lastPage
	resp.From = from
	resp.To = offset + len(data)
	resp.Data = data

	return resp
}

func DownloadPaginatedDataWithContextWithDbConn(ctx context.Context, db *sql.Conn, paginator models.Paginator) (rowData []interface{}, headrs []string) {

	search := paginator.VueTable
	joins := paginator.Joins
	fields := paginator.Fields
	orWhere := paginator.OrWhere
	having := paginator.Having
	groupBy := paginator.GroupBy
	params := paginator.Params
	tableName := paginator.TableName
	primaryKey := paginator.PrimaryKey
	isDebug, _ := strconv.ParseInt(os.Getenv("DEBUG"), 10, 64)

	dialect := paginator.Dialect
	if dialect == "" {

		dialect = "mysql"

	}

	joinQuery := strings.Join(joins[:], " ")
	field := strings.Join(fields[:], ",")

	var headers []string

	for _, h := range fields {

		parts := strings.Split(h, " ")
		headers = append(headers, parts[len(parts)-1])
	}

	whereQuery := func() string {

		if len(orWhere) > 0 {

			return strings.Join(orWhere[:], " AND ")
		}

		return "1"
	}

	havingQuery := func() string {

		if len(having) > 0 {

			return fmt.Sprintf("HAVING %s", strings.Join(having[:], " AND "))
		}

		return ""
	}

	group := func() string {

		if len(groupBy) > 0 {

			return fmt.Sprintf("GROUP BY %s", strings.Join(groupBy[:], " , "))

		}

		return ""
	}

	// build order by query
	sortAllowList := paginator.SortableColumns
	if len(sortAllowList) == 0 {
		sortAllowList = fields
	}

	allowedCols := make(map[string]struct{}, len(sortAllowList))
	for _, c := range sortAllowList {
		allowedCols[strings.ToLower(strings.TrimSpace(c))] = struct{}{}
	}

	orderBy := ""

	if len(search.Sort) > 0 {
		var orders []string

		for _, p := range strings.Split(search.Sort, ",") {
			sortParams := strings.Split(p, "|")
			if len(sortParams) != 2 {
				continue
			}

			col := strings.TrimSpace(sortParams[0])
			if _, ok := allowedCols[strings.ToLower(col)]; !ok {
				continue
			}

			dir := "ASC"
			if strings.EqualFold(strings.TrimSpace(sortParams[1]), "desc") {
				dir = "DESC"
			}

			orders = append(orders, fmt.Sprintf("%s %s", col, dir))
		}

		if len(orders) > 0 {
			orderBy = "ORDER BY " + strings.Join(orders, ",")
		}
	}

	hardLimit, _ := strconv.ParseInt(os.Getenv("HARD_SQL_FETCH_LIMIT"), 10, 64)
	if hardLimit == 0 {

		hardLimit = 200000
	}

	var countQuery string

	if hardLimit == -1 {

		countQuery = buildCountQuery(primaryKey, tableName, joinQuery, whereQuery(), group(), havingQuery(), "")

	} else {

		limitClause := fmt.Sprintf("LIMIT %d", hardLimit)
		countQuery = buildCountQuery(primaryKey, tableName, joinQuery, whereQuery(), group(), havingQuery(), limitClause)

	}

	total := 0

	dbUtil := Db{DBConn: db, Context: ctx, Dialect: dialect}

	dbUtil.SetQuery(countQuery)
	dbUtil.SetParams(params...)

	if isDebug != 0 {

		log.Printf("Count Query | %s", countQuery)
		log.Printf("Params | %v", params...)

	}

	err := dbUtil.FetchOneWithContext().Scan(&total)
	if err != nil {

		log.Printf("got error retrieving total number of records %s ", err.Error())
		return nil, headers
	}

	var sqlQuery string

	if hardLimit == -1 {

		sqlQuery = fmt.Sprintf("SELECT %s FROM %s %s WHERE %s %s %s %s", field, tableName, joinQuery, whereQuery(), group(), havingQuery(), orderBy)

	} else {

		sqlQuery = fmt.Sprintf("SELECT %s FROM %s %s WHERE %s %s %s %s LIMIT %d", field, tableName, joinQuery, whereQuery(), group(), havingQuery(), orderBy, hardLimit)

	}

	dbUtil.SetQuery(sqlQuery)

	if isDebug != 0 {

		log.Printf("Data Query | %s", sqlQuery)

	}

	rows, err := dbUtil.FetchWithContext()
	if err != nil {

		log.Printf("error pulling vuetable data %s", err.Error())
		return nil, headers

	}

	defer rows.Close()

	rowData = paginator.Results(rows)

	return rowData, headers
}

func PaginateDataSlaveWithContextWithDbConn(ctx context.Context, dbSlave *sql.Conn, paginator models.Paginator) models.Pagination {

	search := paginator.VueTable
	joins := paginator.Joins
	fields := paginator.Fields
	orWhere := paginator.OrWhere
	having := paginator.Having
	groupBy := paginator.GroupBy
	params := paginator.Params
	tableName := paginator.TableName
	primaryKey := paginator.PrimaryKey

	dialect := paginator.Dialect
	if dialect == "" {
		dialect = "mysql"
	}

	isDebug, _ := strconv.ParseInt(os.Getenv("DEBUG"), 10, 64)

	perPage := int(search.PerPage)
	page := int(search.Page)

	joinQuery := strings.Join(joins[:], " ")
	field := strings.Join(fields[:], ",")

	whereQuery := func() string {

		if len(orWhere) > 0 {

			return strings.Join(orWhere[:], " AND ")
		}

		return "1"
	}

	havingQuery := func() string {

		if len(having) > 0 {

			return fmt.Sprintf("HAVING %s", strings.Join(having[:], " AND "))
		}

		return ""
	}

	group := func() string {

		if len(groupBy) > 0 {

			return fmt.Sprintf("GROUP BY %s", strings.Join(groupBy[:], " , "))

		}

		return ""
	}

	// build order by query
	sortAllowList := paginator.SortableColumns
	if len(sortAllowList) == 0 {
		sortAllowList = fields
	}

	allowedCols := make(map[string]struct{}, len(sortAllowList))
	for _, c := range sortAllowList {
		allowedCols[strings.ToLower(strings.TrimSpace(c))] = struct{}{}
	}

	orderBy := ""

	if len(search.Sort) > 0 {
		var orders []string

		for _, p := range strings.Split(search.Sort, ",") {
			sortParams := strings.Split(p, "|")
			if len(sortParams) != 2 {
				continue
			}

			col := strings.TrimSpace(sortParams[0])
			if _, ok := allowedCols[strings.ToLower(col)]; !ok {
				continue
			}

			dir := "ASC"
			if strings.EqualFold(strings.TrimSpace(sortParams[1]), "desc") {
				dir = "DESC"
			}

			orders = append(orders, fmt.Sprintf("%s %s", col, dir))
		}

		if len(orders) > 0 {
			orderBy = "ORDER BY " + strings.Join(orders, ",")
		}
	}

	countQuery := buildCountQuery(primaryKey, tableName, joinQuery, whereQuery(), group(), havingQuery(), "")

	total := 0

	dbUtils := Db{DBConnSlave: dbSlave, Context: ctx, Dialect: dialect}

	dbUtils.SetQuery(countQuery)
	dbUtils.SetParams(params...)

	if isDebug != 0 {

		log.Printf("Count Query | %s", countQuery)
		log.Printf("Params | %v", params...)

	}

	err := dbUtils.FetchOneSlaveWithContext().Scan(&total)
	if err != nil {

		log.Printf("got error retrieving total number of records %s ", err.Error())
		return models.Pagination{}
	}

	// calculate offset
	lastPage := CalculateTotalPages(total, perPage)

	currentPage := page - 1
	if currentPage < 0 {
		currentPage = 0
	}

	if lastPage > 0 && currentPage >= lastPage {
		currentPage = lastPage - 1
	}

	offset := currentPage * perPage
	from := offset + 1
	currentPage++

	var limit string

	if dialect == "postgres" {

		limit = fmt.Sprintf("LIMIT %d OFFSET %d", perPage, offset)

	} else {

		limit = fmt.Sprintf("LIMIT %d,%d", offset, perPage)

	}

	sqlQuery := fmt.Sprintf("SELECT %s FROM %s %s WHERE %s %s %s %s %s", field, tableName, joinQuery, whereQuery(), group(), havingQuery(), orderBy, limit)

	if isDebug != 0 {

		log.Printf("Data Query | %s", sqlQuery)

	}

	var resp models.Pagination

	dbUtils.SetQuery(sqlQuery)

	rows, err := dbUtils.FetchSlaveWithContext()
	if err != nil {

		log.Printf("error pulling vuetable data %s", err.Error())

		resp.Total = total
		resp.PerPage = perPage
		resp.CurrentPage = currentPage
		resp.LastPage = lastPage
		resp.From = from
		resp.To = 0
		resp.Data = make(map[string]interface{})

		return resp
	}

	defer rows.Close()

	data := paginator.Results(rows)
	resp.Total = total
	resp.PerPage = perPage
	resp.CurrentPage = currentPage
	resp.LastPage = lastPage
	resp.From = from
	resp.To = offset + len(data)
	resp.Data = data

	return resp
}

func DownloadPaginatedDataSlaveWithContextWithDbConn(ctx context.Context, dbSlave *sql.Conn, paginator models.Paginator) (rowData []interface{}, headrs []string) {

	search := paginator.VueTable
	joins := paginator.Joins
	fields := paginator.Fields
	orWhere := paginator.OrWhere
	having := paginator.Having
	groupBy := paginator.GroupBy
	params := paginator.Params
	tableName := paginator.TableName
	primaryKey := paginator.PrimaryKey
	isDebug, _ := strconv.ParseInt(os.Getenv("DEBUG"), 10, 64)

	dialect := paginator.Dialect
	if dialect == "" {

		dialect = "mysql"

	}

	joinQuery := strings.Join(joins[:], " ")
	field := strings.Join(fields[:], ",")

	var headers []string

	for _, h := range fields {

		parts := strings.Split(h, " ")
		headers = append(headers, parts[len(parts)-1])
	}

	whereQuery := func() string {

		if len(orWhere) > 0 {

			return strings.Join(orWhere[:], " AND ")
		}

		return "1"
	}

	havingQuery := func() string {

		if len(having) > 0 {

			return fmt.Sprintf("HAVING %s", strings.Join(having[:], " AND "))
		}

		return ""
	}

	group := func() string {

		if len(groupBy) > 0 {

			return fmt.Sprintf("GROUP BY %s", strings.Join(groupBy[:], " , "))

		}

		return ""
	}

	// build order by query
	sortAllowList := paginator.SortableColumns
	if len(sortAllowList) == 0 {
		sortAllowList = fields
	}

	allowedCols := make(map[string]struct{}, len(sortAllowList))
	for _, c := range sortAllowList {
		allowedCols[strings.ToLower(strings.TrimSpace(c))] = struct{}{}
	}

	orderBy := ""

	if len(search.Sort) > 0 {
		var orders []string

		for _, p := range strings.Split(search.Sort, ",") {
			sortParams := strings.Split(p, "|")
			if len(sortParams) != 2 {
				continue
			}

			col := strings.TrimSpace(sortParams[0])
			if _, ok := allowedCols[strings.ToLower(col)]; !ok {
				continue
			}

			dir := "ASC"
			if strings.EqualFold(strings.TrimSpace(sortParams[1]), "desc") {
				dir = "DESC"
			}

			orders = append(orders, fmt.Sprintf("%s %s", col, dir))
		}

		if len(orders) > 0 {
			orderBy = "ORDER BY " + strings.Join(orders, ",")
		}
	}

	hardLimit, _ := strconv.ParseInt(os.Getenv("HARD_SQL_FETCH_LIMIT"), 10, 64)

	if hardLimit == 0 {
		hardLimit = 200000
	}

	var countQuery string

	if hardLimit == -1 {

		countQuery = buildCountQuery(primaryKey, tableName, joinQuery, whereQuery(), group(), havingQuery(), "")

	} else {

		limitClause := fmt.Sprintf("LIMIT %d", hardLimit)
		countQuery = buildCountQuery(primaryKey, tableName, joinQuery, whereQuery(), group(), havingQuery(), limitClause)

	}

	total := 0

	dbUtil := Db{DBConnSlave: dbSlave, Context: ctx, Dialect: dialect}

	dbUtil.SetQuery(countQuery)
	dbUtil.SetParams(params...)

	if isDebug != 0 {

		log.Printf("Count Query | %s", countQuery)
		log.Printf("Params | %v", params...)

	}

	err := dbUtil.FetchOneSlaveWithContext().Scan(&total)
	if err != nil {

		log.Printf("got error retrieving total number of records %s ", err.Error())
		return nil, headers
	}

	var sqlQuery string

	if hardLimit == -1 {

		sqlQuery = fmt.Sprintf("SELECT %s FROM %s %s WHERE %s %s %s %s", field, tableName, joinQuery, whereQuery(), group(), havingQuery(), orderBy)

	} else {

		sqlQuery = fmt.Sprintf("SELECT %s FROM %s %s WHERE %s %s %s %s LIMIT %d", field, tableName, joinQuery, whereQuery(), group(), havingQuery(), orderBy, hardLimit)

	}

	dbUtil.SetQuery(sqlQuery)

	if isDebug != 0 {

		log.Printf("Data Query | %s", sqlQuery)

	}

	rows, err := dbUtil.FetchSlaveWithContext()
	if err != nil {

		log.Printf("error pulling vuetable data %s", err.Error())
		return nil, headers

	}

	defer rows.Close()

	rowData = paginator.Results(rows)

	return rowData, headers
}
