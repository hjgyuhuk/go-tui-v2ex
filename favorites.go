package main

import (
	"fmt"

	"go-tui-v2ex/config"
)

// loadFavorites loads the user's favorite nodes
func (app *App) loadFavorites() {
	app.topicMode = modeFavorites
	app.currentPage = 1
	app.topicsList.Clear()

	if len(app.favorites) == 0 {
		app.topicsList.AddItem("No favorites yet", "Press 'f' in a node topic list to add", 0, nil)
		app.infoBar.SetText(fmt.Sprintf(formatFavorites, len(app.favorites)))
		app.pages.ShowPage(pageTopics)
		app.switchView(viewTopics)
		return
	}

	app.infoBar.SetText(fmt.Sprintf(formatFavorites, len(app.favorites)))
	app.topicsList.Clear()

	for i, nodeName := range app.favorites {
		app.topicsList.AddItem(
			fmt.Sprintf(" %d. 📄 %s", i+1, nodeName),
			"Press Enter to browse",
			rune('0'+(i%10)),
			func(name string) func() {
				return func() {
					app.loadNodeTopics(name)
				}
			}(nodeName),
		)
	}

	app.pages.ShowPage(pageTopics)
	app.switchView(viewTopics)
}

// addFavorite adds a node to favorites
func (app *App) addFavorite(nodeName string) {
	if app.isFavorite(nodeName) {
		app.infoBar.SetText(fmt.Sprintf("[yellow]%s is already in favorites[white]", nodeName))
		return
	}

	app.favorites = append(app.favorites, nodeName)
	if err := app.saveFavorites(); err != nil {
		app.infoBar.SetText(fmt.Sprintf("[red]Failed to save favorite: %s[white]", err.Error()))
		return
	}

	app.infoBar.SetText(fmt.Sprintf("[green]Added %s to favorites! ⭐[white]", nodeName))
}

// removeFavorite removes a node from favorites
func (app *App) removeFavorite(nodeName string) {
	for i, fav := range app.favorites {
		if fav == nodeName {
			app.favorites = append(app.favorites[:i], app.favorites[i+1:]...)
			if err := app.saveFavorites(); err != nil {
				app.infoBar.SetText(fmt.Sprintf("[red]Failed to save: %s[white]", err.Error()))
				return
			}
			app.infoBar.SetText(fmt.Sprintf("[green]Removed %s from favorites[white]", nodeName))
			return
		}
	}
}

// toggleFavorite toggles the current node in favorites
func (app *App) toggleFavorite() {
	if app.topicMode != modeNode || app.nodeName == "" {
		app.infoBar.SetText("[yellow]Not in a node topic list[white]")
		return
	}

	if app.isFavorite(app.nodeName) {
		app.removeFavorite(app.nodeName)
	} else {
		app.addFavorite(app.nodeName)
	}
}

// isFavorite checks if a node is in favorites
func (app *App) isFavorite(nodeName string) bool {
	for _, fav := range app.favorites {
		if fav == nodeName {
			return true
		}
	}
	return false
}

// saveFavorites saves favorites to config file
func (app *App) saveFavorites() error {
	cfg := &config.Config{Favorites: app.favorites}
	return config.SaveConfig(cfg)
}
