package report

import "errors"

var ErrorPeriod = errors.New("the period is incorrect")
var ErrorAge = errors.New("the age filter is incorrect")
var ErrorUnknown = errors.New("unknown report")
