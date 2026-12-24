package database

import (
	"strings"
	"testing"
	"time"

	pb "gitlab.com/bvgm/media-server/api/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestBuildFilteredMediaItemsQueryDates(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)

	_, params, err := buildFilteredMediaItemsQuery(&pb.MediaFilter{
		DateFrom: timestamppb.New(from),
		DateTo:   timestamppb.New(to),
	})
	if err != nil {
		t.Fatal(err)
	}

	gotFrom, ok := params["date_from"].(time.Time)
	if !ok {
		t.Fatalf("date_from type = %T, want time.Time", params["date_from"])
	}
	if !gotFrom.Equal(from) {
		t.Fatalf("date_from = %v, want %v", gotFrom, from)
	}

	gotTo, ok := params["date_to"].(time.Time)
	if !ok {
		t.Fatalf("date_to type = %T, want time.Time", params["date_to"])
	}
	if !gotTo.Equal(to) {
		t.Fatalf("date_to = %v, want %v", gotTo, to)
	}
}

func TestBuildFilteredMediaItemsQueryTitleSearch(t *testing.T) {
	query, params, err := buildFilteredMediaItemsQuery(&pb.MediaFilter{
		Title: "krsna",
	})
	if err != nil {
		t.Fatal(err)
	}
	if params["title"] != "krsna" {
		t.Fatalf("title param = %v, want krsna", params["title"])
	}
	if !strings.Contains(query, "m.title ~* :title") {
		t.Fatalf("query missing case-insensitive title filter:\n%s", query)
	}
	if strings.Contains(query, "m.title ~ :title") {
		t.Fatalf("title filter should be case-insensitive (~*):\n%s", query)
	}
	if !strings.Contains(query, "SELECT m.*") {
		t.Fatalf("query should select media columns only:\n%s", query)
	}
	if strings.Contains(query, "DISTINCT m.*, ms.") {
		t.Fatalf("query should not select scripture columns (causes duplicates):\n%s", query)
	}
	if !strings.Contains(query, "GROUP BY m.id") {
		t.Fatalf("query missing GROUP BY m.id dedupe:\n%s", query)
	}
}

func TestBuildFilteredMediaItemsQueryTagSearch(t *testing.T) {
	query, params, err := buildFilteredMediaItemsQuery(&pb.MediaFilter{
		Tags: []uint64{10, 20},
	})
	if err != nil {
		t.Fatal(err)
	}
	tags, ok := params["tags"].([]uint64)
	if !ok || len(tags) != 2 || tags[0] != 10 || tags[1] != 20 {
		t.Fatalf("tags param = %#v, want []uint64{10,20}", params["tags"])
	}
	if !strings.Contains(query, "mt.tag_id IN (:tags)") {
		t.Fatalf("query missing tag filter:\n%s", query)
	}
	if !strings.Contains(query, "GROUP BY m.id") {
		t.Fatalf("query missing GROUP BY m.id dedupe:\n%s", query)
	}
}

func TestBuildFilteredMediaItemsQueryCollectionIncludesSubcollections(t *testing.T) {
	query, params, err := buildFilteredMediaItemsQuery(&pb.MediaFilter{
		CollectionId: 42,
	})
	if err != nil {
		t.Fatal(err)
	}
	if params["collection_id"] != uint64(42) {
		t.Fatalf("collection_id param = %v, want 42", params["collection_id"])
	}
	if !strings.Contains(query, "WITH RECURSIVE subcollections(id) AS") {
		t.Fatalf("query missing recursive subcollections CTE:\n%s", query)
	}
	if !strings.Contains(query, "collection_hierarchy") {
		t.Fatalf("query missing collection_hierarchy expansion:\n%s", query)
	}
	if !strings.Contains(query, "GROUP BY m.id") {
		t.Fatalf("query missing GROUP BY m.id dedupe:\n%s", query)
	}
	if strings.Contains(query, "AND cm.collection_id = :collection_id") {
		t.Fatalf("query should not filter by exact collection only:\n%s", query)
	}
}

func TestBuildFilteredMediaItemsQueryOmitsScriptureAndCategoryFilters(t *testing.T) {
	query, params, err := buildFilteredMediaItemsQuery(&pb.MediaFilter{
		ScriptureId: 1,
		CategoryId:  2,
		Chapters:    []uint32{3},
		Cantos:      []uint32{4},
		Verses:      []uint32{5},
		Title:       "krsna",
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(query, "media_scripture") || strings.Contains(query, "category") {
		t.Fatalf("query should not reference scripture/category tables:\n%s", query)
	}
	if strings.Contains(query, "scripture_id") || strings.Contains(query, "chapter") || strings.Contains(query, "canto") || strings.Contains(query, "verse") {
		t.Fatalf("query should not reference scripture/category filters:\n%s", query)
	}
	if _, ok := params["scripture_id"]; ok {
		t.Fatalf("unexpected scripture_id param: %#v", params)
	}
	if _, ok := params["category_id"]; ok {
		t.Fatalf("unexpected category_id param: %#v", params)
	}
	if params["title"] != "krsna" {
		t.Fatalf("title param = %v, want krsna", params["title"])
	}
}
