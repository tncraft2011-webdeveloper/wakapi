package services

import (
	"testing"
	"time"

	"github.com/muety/wakapi/config"
	"github.com/muety/wakapi/helpers"
	"github.com/muety/wakapi/mocks"
	"github.com/muety/wakapi/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestActivityService_GetChart_LinksToDays(t *testing.T) {
	config.Set(config.Empty())

	// far ahead of UTC, to ensure days are resolved in the user's time zone
	user := &models.User{ID: TestUserId, Location: "Pacific/Kiritimati"}

	summaryService := new(mocks.SummaryServiceMock)
	summaryService.On("Retrieve", mock.Anything, mock.Anything, user, mock.Anything, mock.Anything).Return(models.NewEmptySummary(), nil)

	sut := NewActivityService(summaryService)
	chart, err := sut.GetChart(user, models.IntervalPast12Months, false, true, true, false)
	assert.Nil(t, err)

	today := time.Now().In(user.TZ())
	for _, day := range []time.Time{today, today.AddDate(0, 0, -1), today.AddDate(0, -6, 0)} {
		assert.Contains(t, chart, `<a xlink:href="summary?from=`+helpers.FormatDate(day)+`&amp;to=`+helpers.FormatDate(day.AddDate(0, 0, 1))+`"`)
	}

	// must not get the linked chart from cache
	chart, err = sut.GetChart(user, models.IntervalPast12Months, false, true, false, false)
	assert.Nil(t, err)
	assert.NotContains(t, chart, "<a ")
}
