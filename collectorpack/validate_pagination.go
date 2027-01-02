// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collectorpack

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// maxPageSize bounds a declared page_size.
const maxPageSize = 10000

// paginationFields lists, per mode, the optional fields a spec may set beyond
// mode. Anything else set for that mode is rejected so a typo never silently
// changes paging behavior.
var paginationFields = map[PaginationMode][]string{
	PaginationNone:     nil,
	PaginationPage:     {"page_param", "start_page", "per_page_param", "page_size", "has_more_path"},
	PaginationOffset:   {"offset_param", "limit_param", "page_size", "more_path", "total_path"},
	PaginationCursor:   {"cursor_param", "cursor_body_path", "next_cursor_path", "has_more_path", "per_page_param", "page_size"},
	PaginationNextLink: {"require_results_true", "per_page_param", "page_size"},
}

func setPaginationFields(pg PaginationSpec) []string {
	var set []string
	add := func(name string, ok bool) {
		if ok {
			set = append(set, name)
		}
	}
	add("page_param", pg.PageParam != "")
	add("start_page", pg.StartPage != 0)
	add("per_page_param", pg.PerPageParam != "")
	add("page_size", pg.PageSize != 0)
	add("offset_param", pg.OffsetParam != "")
	add("limit_param", pg.LimitParam != "")
	add("more_path", pg.MorePath != "")
	add("total_path", pg.TotalPath != "")
	add("cursor_param", pg.CursorParam != "")
	add("cursor_body_path", pg.CursorBodyPath != "")
	add("next_cursor_path", pg.NextCursorPath != "")
	add("has_more_path", pg.HasMorePath != "")
	add("require_results_true", pg.RequireResultsTrue)
	return set
}

func checkPagination(ep Endpoint) error {
	pg := *ep.Pagination
	allowed, ok := paginationFields[pg.Mode]
	if !ok {
		return fmt.Errorf("pagination.mode %q is not none, page, offset, cursor, or next_link", pg.Mode)
	}
	for _, field := range setPaginationFields(pg) {
		if !slices.Contains(allowed, field) {
			return fmt.Errorf("pagination.%s is not valid for mode %s", field, pg.Mode)
		}
	}
	if pg.PageSize < 0 || pg.PageSize > maxPageSize {
		return fmt.Errorf("pagination.page_size %d must be in [0, %d]", pg.PageSize, maxPageSize)
	}
	if pg.Mode != PaginationOffset && (pg.PerPageParam == "") != (pg.PageSize == 0) {
		return errors.New("pagination.per_page_param and pagination.page_size go together")
	}
	params := []string{pg.PageParam, pg.PerPageParam, pg.OffsetParam, pg.LimitParam, pg.CursorParam}
	for _, name := range params {
		if name != "" && !queryNameRE.MatchString(name) {
			return fmt.Errorf("pagination parameter %q must match %s", name, queryNameRE)
		}
	}
	paths := map[string]string{
		"more_path": pg.MorePath, "total_path": pg.TotalPath, "next_cursor_path": pg.NextCursorPath,
		"has_more_path": pg.HasMorePath, "cursor_body_path": pg.CursorBodyPath,
	}
	for _, field := range []string{"more_path", "total_path", "next_cursor_path", "has_more_path", "cursor_body_path"} {
		if err := checkPathField("pagination."+field, paths[field], false); err != nil {
			return err
		}
	}
	return checkPaginationMode(ep, pg)
}

func checkPaginationMode(ep Endpoint, pg PaginationSpec) error {
	switch pg.Mode {
	case PaginationPage:
		if pg.PageParam == "" {
			return errors.New("pagination.page_param is required for mode page")
		}
		// Normalized rewrites an omitted (0) start_page to 1; zero-indexed
		// APIs use offset mode instead.
		if pg.StartPage < 1 {
			return errors.New("pagination.start_page must be at least 1")
		}
	case PaginationOffset:
		if pg.OffsetParam == "" || pg.LimitParam == "" || pg.PageSize == 0 {
			return errors.New("pagination mode offset requires offset_param, limit_param, and page_size")
		}
		if pg.MorePath != "" && pg.TotalPath != "" {
			return errors.New("pagination mode offset takes at most one of more_path or total_path")
		}
	case PaginationCursor:
		return checkCursorPagination(ep, pg)
	}
	return nil
}

func checkCursorPagination(ep Endpoint, pg PaginationSpec) error {
	if pg.NextCursorPath == "" {
		return errors.New("pagination.next_cursor_path is required for mode cursor")
	}
	if (pg.CursorParam == "") == (pg.CursorBodyPath == "") {
		return errors.New("pagination mode cursor needs exactly one of cursor_param or cursor_body_path")
	}
	if pg.CursorBodyPath == "" {
		return nil
	}
	if ep.Method != MethodPost {
		return errors.New("pagination.cursor_body_path requires method POST")
	}
	if strings.Count(pg.CursorBodyPath, ".") >= maxBodyDepth {
		return fmt.Errorf("pagination.cursor_body_path nests deeper than %d levels", maxBodyDepth)
	}
	return nil
}
