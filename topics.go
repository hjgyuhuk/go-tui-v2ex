package main

import (
	"fmt"

	"go-tui-v2ex/api"
)

// loadNodeTopics loads topics for a node
func (app *App) loadNodeTopics(nodeName string) {
	app.loadNodeTopicsPage(nodeName, 1)
}

// loadNodeTopicsPage loads a specific page of topics for a node
func (app *App) loadNodeTopicsPage(nodeName string, page int) {
	app.nodeName = nodeName
	app.currentPage = page
	app.topicMode = modeNode
	app.infoBar.SetText(fmt.Sprintf(formatNodePage, nodeName, page))

	app.showLoading()
	app.pages.ShowPage(pageTopics)
	app.switchView(viewTopics)

	go func() {
		topics, err := app.client.GetNodeTopics(nodeName, page)
		if err != nil {
			app.showError(err)
			return
		}

		app.tviewApp.QueueUpdateDraw(func() {
			app.renderTopicList(topics)
		})
	}()
}

// loadHotTopics loads hot topics from V2EX
func (app *App) loadHotTopics() {
	app.topicMode = modeHot
	app.currentPage = 1
	app.infoBar.SetText("[cyan]🔥 Loading hot topics...[white]")

	app.showLoading()
	app.pages.ShowPage(pageTopics)
	app.switchView(viewTopics)

	go func() {
		topics, err := app.client.GetHotTopics()
		if err != nil {
			app.showError(err)
			return
		}

		app.allTopicsCache = topics
		app.tviewApp.QueueUpdateDraw(func() {
			app.displayTopicsPage(1)
			totalPages := (len(topics) + app.topicsPerPage - 1) / app.topicsPerPage
			app.infoBar.SetText(fmt.Sprintf(formatHotTopics, 1, totalPages, len(topics)))
		})
	}()
}

// loadLatestTopics loads latest topics from V2EX
func (app *App) loadLatestTopics() {
	app.topicMode = modeLatest
	app.currentPage = 1
	app.infoBar.SetText("[cyan]✨ Loading latest topics...[white]")

	app.showLoading()
	app.pages.ShowPage(pageTopics)
	app.switchView(viewTopics)

	go func() {
		topics, err := app.client.GetLatestTopics()
		if err != nil {
			app.showError(err)
			return
		}

		app.allTopicsCache = topics
		app.tviewApp.QueueUpdateDraw(func() {
			app.displayTopicsPage(1)
			totalPages := (len(topics) + app.topicsPerPage - 1) / app.topicsPerPage
			app.infoBar.SetText(fmt.Sprintf(formatLatestTopics, 1, totalPages, len(topics)))
		})
	}()
}

// renderTopicList renders a list of topics
func (app *App) renderTopicList(topics []*api.TopicListItem) {
	app.topicsList.Clear()

	if len(topics) == 0 {
		app.topicsList.AddItem(colorNoData, "", 0, nil)
		return
	}

	for i, topic := range topics {
		app.topicsList.AddItem(
			formatTopicItem(i+1, topic.Title),
			formatTopicSecondary(topic),
			0,
			app.makeTopicSelectedHandler(topic.ID),
		)
	}
}

// displayTopicsPage displays a specific page of topics from the cache
func (app *App) displayTopicsPage(page int) {
	app.topicsList.Clear()

	if len(app.allTopicsCache) == 0 {
		app.topicsList.AddItem(colorNoData, "", 0, nil)
		return
	}

	start := (page - 1) * app.topicsPerPage
	end := start + app.topicsPerPage
	if end > len(app.allTopicsCache) {
		end = len(app.allTopicsCache)
	}

	for i := start; i < end; i++ {
		topic := app.allTopicsCache[i]
		app.topicsList.AddItem(
			formatTopicItem(i-start+1, topic.Title),
			formatTopicSecondary(topic),
			0,
			app.makeTopicSelectedHandler(topic.ID),
		)
	}
}

// formatTopicItem formats the primary text for a topic item
func formatTopicItem(index int, title string) string {
	return fmt.Sprintf(" %d. %s", index, title)
}

// formatTopicSecondary formats the secondary text for a topic item
func formatTopicSecondary(topic *api.TopicListItem) string {
	return fmt.Sprintf("Replies: %d | By: %s", topic.Replies, topic.LastReplyBy)
}

// makeTopicSelectedHandler creates a handler for topic selection
func (app *App) makeTopicSelectedHandler(topicID int) func() {
	return func() {
		app.loadTopicDetail(topicID)
	}
}

// nextPage goes to next page of topics
func (app *App) nextPage() {
	switch app.currentView {
	case viewTopics:
		if app.topicMode == modeHot || app.topicMode == modeLatest {
			app.nextClientPage()
		} else {
			app.nextServerPage()
		}
	}
}

// prevPage goes to previous page of topics
func (app *App) prevPage() {
	if app.currentView != viewTopics || app.currentPage <= 1 {
		return
	}

	if app.topicMode == modeHot || app.topicMode == modeLatest {
		app.prevClientPage()
	} else {
		app.prevServerPage()
	}
}

// nextClientPage moves to next page in client-side cached data
func (app *App) nextClientPage() {
	totalPages := (len(app.allTopicsCache) + app.topicsPerPage - 1) / app.topicsPerPage
	if app.currentPage < totalPages {
		app.currentPage++
		app.displayTopicsPage(app.currentPage)
		app.infoBar.SetText(fmt.Sprintf("%s | Page: %d/%d (%d total)",
			getModeLabel(app.topicMode), app.currentPage, totalPages, len(app.allTopicsCache)))
	}
}

// prevClientPage moves to previous page in client-side cached data
func (app *App) prevClientPage() {
	if app.currentPage > 1 {
		app.currentPage--
		app.displayTopicsPage(app.currentPage)
		totalPages := (len(app.allTopicsCache) + app.topicsPerPage - 1) / app.topicsPerPage
		app.infoBar.SetText(fmt.Sprintf("%s | Page: %d/%d (%d total)",
			getModeLabel(app.topicMode), app.currentPage, totalPages, len(app.allTopicsCache)))
	}
}

// nextServerPage loads next page from server
func (app *App) nextServerPage() {
	app.loadNodeTopicsPage(app.nodeName, app.currentPage+1)
}

// prevServerPage loads previous page from server
func (app *App) prevServerPage() {
	if app.currentPage > 1 {
		app.loadNodeTopicsPage(app.nodeName, app.currentPage-1)
	}
}

// getModeLabel returns the label for the current topic mode
func getModeLabel(mode string) string {
	switch mode {
	case modeHot:
		return "🔥 Hot Topics"
	case modeLatest:
		return "✨ Latest Topics"
	case modeNode:
		return "Node"
	case modeFavorites:
		return "⭐ My Favorites"
	default:
		return "Topics"
	}
}
