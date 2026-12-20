package downloader

import "errors"

type Segment struct {
	Index int
	Start int64
	End   int64
}

func PlanSegments(
	size int64,
	segmentCount int,
) ([]Segment, error) {
	if size < 0 {
		return nil, errors.New(
			"resource size cannot be negative",
		)
	}

	if segmentCount <= 0 {
		return nil, errors.New(
			"segment count must be positive",
		)
	}

	if size == 0 {
		return []Segment{}, nil
	}

	if int64(segmentCount) > size {
		segmentCount = int(size)
	}

	count := int64(segmentCount)

	baseSize := size / count
	remainder := size % count

	segments := make(
		[]Segment,
		0,
		segmentCount,
	)

	var start int64

	for i := 0; i < segmentCount; i++ {
		length := baseSize

		if int64(i) < remainder {
			length++
		}

		end := start + length - 1

		segments = append(
			segments,
			Segment{
				Index: i,
				Start: start,
				End:   end,
			},
		)

		start = end + 1
	}

	return segments, nil
}
