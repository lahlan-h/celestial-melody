package app

import (
	"time"

	"github.com/lahlan-h/celestial-melody/internal/scene"
	"github.com/lahlan-h/celestial-melody/internal/updater"
)

const (
	updatedMarkLength = 5 * time.Second
	failedMarkLength  = time.Minute

	// The app starts anew with every change of release, so it finds the result already there. One this recent
	// is why it was started; an older one has been shown before.
	recentResult = 5 * time.Minute
)

// marks decides which dot belongs in the corner of the display.
type marks struct {
	// standing is the mark that stays until its cause has gone.
	standing scene.Mark
	// hasReport and result are what the updater said last.
	hasReport bool
	result    updater.LastResult
}

// next returns the mark to begin now and for how long, 0 for as long as it stands. isNew is false when the
// display already shows what it should.
func (m *marks) next(
	detailsWrong bool, report *updater.Status, now time.Time,
) (mark scene.Mark, lasting time.Duration, isNew bool) {
	ended := m.takeResult(report, now)

	standing := scene.MarkNone
	switch {
	case detailsWrong:
		standing = scene.MarkWifiDetailsWrong
	case report != nil && isInstalling(report.Phase):
		standing = scene.MarkUpdating
	}
	hasChanged := standing != m.standing
	m.standing = standing

	switch {
	case standing != scene.MarkNone:
		return standing, 0, hasChanged
	case ended == "":
		return scene.MarkNone, 0, hasChanged
	case ended == resultInstalled:
		return scene.MarkUpdated, updatedMarkLength, true
	default:
		return scene.MarkUpdateFailed, failedMarkLength, true
	}
}

// takeResult returns how an update ended, once, and "" when none has.
func (m *marks) takeResult(report *updater.Status, now time.Time) string {
	if report == nil {
		return ""
	}
	var result updater.LastResult
	if report.LastResult != nil {
		result = *report.LastResult
	}
	isFirst := !m.hasReport
	isSame := result == m.result
	m.hasReport, m.result = true, result

	if isSame {
		return ""
	}
	if isFirst {
		at, err := time.Parse(time.RFC3339, result.At)
		if err != nil || now.Sub(at).Abs() > recentResult {
			return ""
		}
	}
	return result.Result
}
