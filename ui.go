package main

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// layouts holds all layout containers
var layouts map[string]*tview.Flex

// setupUI sets up the TUI layout
func (app *App) setupUI() {
	app.createComponents()
	app.createLayouts()
	app.addPages()
	app.setupKeyHandlers()
}

// createComponents creates all UI components
func (app *App) createComponents() {
	app.mainMenu = tview.NewList().
		ShowSecondaryText(true).
		SetHighlightFullLine(true)

	app.nodeInput = tview.NewInputField().
		SetLabel(nodeInputLabel).
		SetFieldWidth(nodeInputFieldWidth).
		SetDoneFunc(app.handleNodeInputDone)

	app.topicsList = tview.NewList().
		ShowSecondaryText(true).
		SetHighlightFullLine(true)

	app.topicDetail = tview.NewTextView().
		SetDynamicColors(true).
		SetScrollable(true).
		SetWordWrap(true)

	app.helpText = tview.NewTextView().
		SetDynamicColors(true).
		SetText(navHelp)

	app.infoBar = tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignCenter)

	app.setupMainMenu()
}

// setupMainMenu adds menu items to the main menu
func (app *App) setupMainMenu() {
	app.mainMenu.AddItem(menuHotTopics, menuHotTopicsDesc, 0, func() {
		app.loadHotTopics()
	})
	app.mainMenu.AddItem(menuLatestTopics, menuLatestDesc, 0, func() {
		app.loadLatestTopics()
	})
	app.mainMenu.AddItem(menuFavorites, menuFavoritesDesc, 0, func() {
		app.loadFavorites()
	})
	app.mainMenu.AddItem(menuSearchNode, menuSearchNodeDesc, 0, func() {
		app.pages.SwitchToPage(pageNodeInput)
		app.switchView(viewNodeInput)
		app.tviewApp.SetFocus(app.nodeInput)
	})
}

// handleNodeInputDone handles the node input field completion
func (app *App) handleNodeInputDone(key tcell.Key) {
	if key == tcell.KeyEnter {
		nodeName := app.nodeInput.GetText()
		if nodeName != "" {
			app.loadNodeTopics(nodeName)
		}
	} else if key == tcell.KeyEscape {
		app.nodeInput.SetText("")
		app.pages.SwitchToPage(pageMainMenu)
		app.switchView(viewMainMenu)
	}
}

// createLayouts creates all layout containers
func (app *App) createLayouts() {
	mainMenuLayout := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewTextView().SetText(mainMenuTitle).SetTextAlign(tview.AlignCenter), 1, 1, false).
		AddItem(nil, 1, 1, false).
		AddItem(app.mainMenu, 0, 1, true).
		AddItem(app.helpText, 4, 1, false).
		AddItem(nil, 0, 1, false)

	inputLayout := tview.NewFlex().
		SetDirection(tview.FlexColumn).
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(nil, 2, 1, false).
			AddItem(tview.NewTextView().SetText(searchNodeTitle).SetTextAlign(tview.AlignCenter), 1, 1, false).
			AddItem(app.nodeInput, 1, 1, true).
			AddItem(app.helpText, 0, 1, false), 0, 1, true)

	topicsLayout := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(app.infoBar, 1, 1, false).
		AddItem(app.topicsList, 0, 1, true).
		AddItem(app.helpText, 3, 1, false)

	detailLayout := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(app.infoBar, 1, 1, false).
		AddItem(app.topicDetail, 0, 1, true).
		AddItem(app.helpText, 3, 1, false)

	layouts = map[string]*tview.Flex{
		pageMainMenu:  mainMenuLayout,
		pageNodeInput: inputLayout,
		pageTopics:    topicsLayout,
		pageDetail:    detailLayout,
	}
}

// addPages adds all pages to the pages container
func (app *App) addPages() {
	app.pages.AddPage(pageMainMenu, layouts[pageMainMenu], true, true)
	app.pages.AddPage(pageNodeInput, layouts[pageNodeInput], true, false)
	app.pages.AddPage(pageTopics, layouts[pageTopics], true, false)
	app.pages.AddPage(pageDetail, layouts[pageDetail], true, false)
}

// setupKeyHandlers sets up keyboard event handlers
func (app *App) setupKeyHandlers() {
	app.tviewApp.SetInputCapture(app.handleKeyEvent)
}
