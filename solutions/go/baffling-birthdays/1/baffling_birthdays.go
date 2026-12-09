package bafflingbirthdays

import (
	"math/rand"
	"time"
)

func SharedBirthday(dates []time.Time) bool {
	type md struct {
		month time.Month
		day   int
	}
	seen := make(map[md]struct{}, len(dates))
	for _, d := range dates {
		key := md{d.Month(), d.Day()}
		if _, ok := seen[key]; ok {
			return true
		}
		seen[key] = struct{}{}
	}
	return false
}

func isLeap(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}

func RandomBirthdates(size int) []time.Time {
	dates := make([]time.Time, size)
	for i := range dates {
		year := 1900 + rand.Intn(121)
		for isLeap(year) {
			year = 1900 + rand.Intn(121)
		}
		dayOfYear := rand.Intn(365)
		dates[i] = time.Date(year, time.January, 1+dayOfYear, 0, 0, 0, 0, time.UTC)
	}
	return dates
}

func EstimatedProbability(size int) float64 {
	const trials = 10000
	hits := 0
	for i := 0; i < trials; i++ {
		if SharedBirthday(RandomBirthdates(size)) {
			hits++
		}
	}
	return float64(hits) / float64(trials) * 100
}