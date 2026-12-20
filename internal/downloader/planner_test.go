package downloader

import (
	"reflect"
	"testing"
)

func TestPlanSegments(t *testing.T) {
	tests := []struct {
		name         string
		size         int64
		segmentCount int
		want         []Segment
		wantErr      bool
	}{
		{
			name:         "empty-resource",
			size:         0,
			segmentCount: 4,
			want:         []Segment{},
		},
		{
			name:         "single-byte",
			size:         1,
			segmentCount: 4,
			want: []Segment{
				{Index: 0, Start: 0, End: 0},
			},
		},
		{
			name:         "balanced-three-segments",
			size:         10,
			segmentCount: 3,
			want: []Segment{
				{Index: 0, Start: 0, End: 3},
				{Index: 1, Start: 4, End: 6},
				{Index: 2, Start: 7, End: 9},
			},
		},
		{
			name:         "four-segments",
			size:         10,
			segmentCount: 4,
			want: []Segment{
				{Index: 0, Start: 0, End: 2},
				{Index: 1, Start: 3, End: 5},
				{Index: 2, Start: 6, End: 7},
				{Index: 3, Start: 8, End: 9},
			},
		},
		{
			name:         "more-segments-than-bytes",
			size:         3,
			segmentCount: 10,
			want: []Segment{
				{Index: 0, Start: 0, End: 0},
				{Index: 1, Start: 1, End: 1},
				{Index: 2, Start: 2, End: 2},
			},
		},
		{
			name:         "negative-size",
			size:         -1,
			segmentCount: 2,
			wantErr:      true,
		},
		{
			name:         "zero-segment-count",
			size:         100,
			segmentCount: 0,
			wantErr:      true,
		},
		{
			name:         "negative-segment-count",
			size:         100,
			segmentCount: -2,
			wantErr:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := PlanSegments(
				tt.size,
				tt.segmentCount,
			)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected an error")
				}

				return
			}

			if err != nil {
				t.Fatal(err)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf(
					"segments = %+v, want %+v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestPlanSegmentsCoverage(t *testing.T) {
	for size := int64(1); size <= 64; size++ {
		for count := 1; count <= 16; count++ {
			segments, err := PlanSegments(
				size,
				count,
			)

			if err != nil {
				t.Fatal(err)
			}

			expectedCount := count

			if int64(expectedCount) > size {
				expectedCount = int(size)
			}

			if len(segments) != expectedCount {
				t.Fatalf(
					"size=%d count=%d: got %d segments, want %d",
					size,
					count,
					len(segments),
					expectedCount,
				)
			}

			var next int64

			for i, segment := range segments {
				if segment.Index != i {
					t.Fatalf(
						"unexpected index: got %d, want %d",
						segment.Index,
						i,
					)
				}

				if segment.Start != next {
					t.Fatalf(
						"gap or overlap: segment %d starts at %d, want %d",
						i,
						segment.Start,
						next,
					)
				}

				if segment.End < segment.Start {
					t.Fatalf(
						"invalid segment: %+v",
						segment,
					)
				}

				next = segment.End + 1
			}

			if next != size {
				t.Fatalf(
					"segments cover %d bytes, want %d",
					next,
					size,
				)
			}
		}
	}
}
