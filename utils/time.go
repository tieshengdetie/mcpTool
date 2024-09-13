package utils

import (
	"dreamEbagCommand/constants"
	"time"
)

// GetThisWeek 获取本周的开始和结束时间
func GetThisWeek() (time.Time, time.Time) {
	now := time.Now()
	weekday := now.Weekday()
	startOfWeek := now.AddDate(0, 0, -int(weekday))
	endOfWeek := startOfWeek.AddDate(0, 0, 6)
	return startOfWeek, endOfWeek
}

// GetThisMonth 获取本月的开始和结束时间
func GetThisMonth() (time.Time, time.Time) {
	now := time.Now()
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	endOfMonth := startOfMonth.AddDate(0, 1, -1)
	return startOfMonth, endOfMonth
}

// GetLastOneMonth 获取最近一个月的开始和结束时间
func GetLastOneMonth() (time.Time, time.Time) {
	now := time.Now()
	startOfMonth := now.AddDate(0, -1, 0)
	return startOfMonth, now
}

// GetLastThreeMonths 获取近三个月的开始和结束时间
func GetLastThreeMonths() (time.Time, time.Time) {
	now := time.Now()
	startOfLastThreeMonths := now.AddDate(0, -3, 0)
	endOfLastThreeMonths := now
	return startOfLastThreeMonths, endOfLastThreeMonths
}

// GetThisSemester 获取本学期的开始和结束时间（假设本学期从3月1日开始，到8月31日结束）
func GetThisSemester() (time.Time, time.Time) {
	now := time.Now()
	year := now.Year()
	var startOfSemester, endOfSemester time.Time

	if now.Month() >= time.March && now.Month() <= time.August {
		startOfSemester = time.Date(year, time.March, 1, 0, 0, 0, 0, now.Location())
		endOfSemester = time.Date(year, time.August, 31, 23, 59, 59, 0, now.Location())
	} else {
		startOfSemester = time.Date(year, time.September, 1, 0, 0, 0, 0, now.Location())
		endOfSemester = time.Date(year+1, time.February, 28, 23, 59, 59, 0, now.Location())
		// 如果是闰年，2月应有29天
		if (year+1)%4 == 0 && ((year+1)%100 != 0 || (year+1)%400 == 0) {
			endOfSemester = time.Date(year+1, time.February, 29, 23, 59, 59, 0, now.Location())
		}
	}

	return startOfSemester, endOfSemester
}

func GetStartAndEndTime(strTime string) (startTime, endTime time.Time) {

	switch strTime {
	case constants.ThisWeek:
		startTime, endTime = GetThisWeek()
	case constants.ThisMonth:
		startTime, endTime = GetThisMonth()
	case constants.LastOneMonth:
		startTime, endTime = GetLastOneMonth()
	case constants.LastThreeMonths:
		startTime, endTime = GetLastThreeMonths()
	case constants.ThisSemester:
		startTime, endTime = GetThisSemester()
	default:
		startTime, endTime = time.Now(), time.Now()
	}

	return
}
