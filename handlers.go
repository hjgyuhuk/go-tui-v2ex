package main

import (
	"github.com/gdamore/tcell/v2"
)

// handleKeyEvent handles all keyboard events
func (app *App) handleKeyEvent(event *tcell.EventKey) *tcell.EventKey {
	if event.Key() == tcell.KeyCtrlC {
		app.tviewApp.Stop()
		return nil
	}

	switch app.currentView {
	case viewMainMenu:
		return app.handleMainMenuKeys(event)
	case viewTopics:
		return app.handleTopicsKeys(event)
	case viewDetail:
		return app.handleDetailKeys(event)
	}

	return event
}

// handleMainMenuKeys handles keyboard events in main menu
func (app *App) handleMainMenuKeys(event *tcell.EventKey) *tcell.EventKey {
	if event.Key() != tcell.KeyRune {
		return event
	}

	switch event.Rune() {
	case 'j':
		if item := app.mainMenu.GetCurrentItem(); item < app.mainMenu.GetItemCount()-1 {
			app.mainMenu.SetCurrentItem(item + 1)
			app.tviewApp.ForceDraw()
		}
		return nil
	case 'k':
		if item := app.mainMenu.GetCurrentItem(); item > 0 {
			app.mainMenu.SetCurrentItem(item - 1)
			app.tviewApp.ForceDraw()
		}
		return nil
	}

	return event
}

// handleTopicsKeys handles keyboard events in topics view
func (app *App) handleTopicsKeys(event *tcell.EventKey) *tcell.EventKey {
	if event.Key() == tcell.KeyEscape {
		app.topicsList.Clear()
		app.allTopicsCache = nil
		app.pages.SwitchToPage(pageMainMenu)
		app.switchView(viewMainMenu)
		app.tviewApp.SetFocus(app.mainMenu)
		return nil
	}

	if event.Key() == tcell.KeyRight || (event.Key() == tcell.KeyRune && event.Rune() == 'l') {
		app.nextPage()
		return nil
	}

	if event.Key() == tcell.KeyLeft || (event.Key() == tcell.KeyRune && event.Rune() == 'h') {
		app.prevPage()
		return nil
	}

	if event.Key() == tcell.KeyRune {
		switch event.Rune() {
		case 'j', 'J':
			app.moveListSelection(1)
			return nil
		case 'k', 'K':
			app.moveListSelection(-1)
			return nil
		case 'r', 'R':
			app.refreshCurrentMode()
			return nil
		case 'f', 'F':
			app.toggleFavorite()
			return nil
		}
	}

	return event
}

// handleDetailKeys handles keyboard events in detail view
func (app *App) handleDetailKeys(event *tcell.EventKey) *tcell.EventKey {
	if event.Key() == tcell.KeyRune {
		switch event.Rune() {
		case 'n', 'N':
			if app.hasMoreReplies && !app.allRepliesLoaded && !app.loadingReplies {
				app.repliesPage++
				app.loadMoreReplies()
				return nil
			}
		case 'u', 'U':
			return tcell.NewEventKey(tcell.KeyPgUp, 0, tcell.ModNone)
		case 'd', 'D':
			return tcell.NewEventKey(tcell.KeyPgDn, 0, tcell.ModNone)
		}
	}

	if event.Key() == tcell.KeyEscape {
		app.pages.SwitchToPage(pageTopics)
		app.switchView(viewTopics)
		app.hasMoreReplies = false
		app.topicDetailText = ""
		app.loadingReplies = false
		return nil
	}

	return event
}

// moveListSelection moves the list selection up or down
func (app *App) moveListSelection(delta int) {
	current := app.topicsList.GetCurrentItem()
	total := app.topicsList.GetItemCount()
	next := current + delta

	if next >= 0 && next < total {
		app.topicsList.SetCurrentItem(next)
		app.tviewApp.ForceDraw()
	}
}

// refreshCurrentMode reloads content based on current mode
func (app *App) refreshCurrentMode() {
	switch app.topicMode {
	case modeHot:
		app.allTopicsCache = nil
		app.loadHotTopics()
	case modeLatest:
		app.allTopicsCache = nil
		app.loadLatestTopics()
	case modeNode:
		app.loadNodeTopics(app.nodeName)
	}
}
