package database

import (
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
