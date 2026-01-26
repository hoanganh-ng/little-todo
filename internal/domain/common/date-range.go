package common

import "time"

type DateRange struct {
	Start time.Time
	End   time.Time
}

func NewDateRange(start, end time.Time) DateRange {
	return DateRange{
		Start: start,
		End:   end,
	}
}

func DateRangeFromStrings(startStr, endStr, layout string) (DateRange, error) {
	start, err := time.Parse(layout, startStr)
	if err != nil {
		return DateRange{}, err
	}
	end, err := time.Parse(layout, endStr)
	if err != nil {
		return DateRange{}, err
	}
	return DateRange{
		Start: start,
		End:   end,
	}, nil
}

func (dr DateRange) IsValid() bool {
	return dr.Start.Local().Before(dr.End)
}
