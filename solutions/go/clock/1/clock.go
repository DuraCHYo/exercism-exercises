package clock

import "fmt"

type Clock struct {
	minutes int
}

func New(h, m int) Clock {
	return Clock{minutes: normalize(h*60 + m)}
}

func (c Clock) Add(m int) Clock {
	return Clock{minutes: normalize(c.minutes + m)}
}

func (c Clock) Subtract(m int) Clock {
	return Clock{minutes: normalize(c.minutes - m)}
}

func (c Clock) String() string {
	return fmt.Sprintf("%02d:%02d", c.minutes/60, c.minutes%60)
}

func normalize(total int) int {
	return ((total % 1440) + 1440) % 1440
}