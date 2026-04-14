package main

import (
	"fmt"
	"strings"

	"go-tui-v2ex/api"
)

// loadTopicDetail loads and displays a topic with its replies
func (app *App) loadTopicDetail(topicID int) {
	app.currentTopicID = topicID
	app.repliesPage = 1
	app.hasMoreReplies = true
	app.allRepliesLoaded = false
	app.loadingReplies = false
	app.topicDetailText = ""
	app.allRepliesCache = nil
	app.infoBar.SetText(fmt.Sprintf(formatLoadingTopic, topicID))
	app.pages.ShowPage(pageDetail)
	app.switchView(viewDetail)
	app.topicDetail.SetText(colorLoading)

	go func() {
		topic, err := app.client.GetTopic(topicID)
		if err != nil {
			app.tviewApp.QueueUpdateDraw(func() {
				app.topicDetail.SetText(fmt.Sprintf(colorError, err.Error()))
			})
			return
		}

		app.currentTopic = topic
		app.buildTopicText(topic)

		if topic.Replies > 0 {
			app.loadFirstReplies(topicID, topic.Replies)
		} else {
			app.tviewApp.QueueUpdateDraw(func() {
				app.updateTopicInfoBar(topic)
			})
		}
	}()
}

// buildTopicText builds the text for a topic
func (app *App) buildTopicText(topic *api.Topic) {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("[yellow][bold]%s[white]\n\n", topic.Title))
	sb.WriteString(fmt.Sprintf("[cyan]Author:[white] %s\n", topic.Member.Username))
	sb.WriteString(fmt.Sprintf("[cyan]Node:[white] %s\n", topic.Node.Title))
	sb.WriteString(fmt.Sprintf("[cyan]Replies:[white] %d\n\n", topic.Replies))

	contentText := htmlToText(topic.ContentRendered)
	if contentText == "" {
		contentText = htmlToText(topic.Content)
	}
	sb.WriteString(fmt.Sprintf("%s\n\n", contentText))

	app.topicDetailText = sb.String()

	if topic.Replies > 0 {
		app.topicDetailText += formatLoadingReplies
	}

	app.tviewApp.QueueUpdateDraw(func() {
		app.topicDetail.SetText(app.topicDetailText)
		app.topicDetail.ScrollToBeginning()
	})
}

// loadFirstReplies loads the first page of replies
func (app *App) loadFirstReplies(topicID int, totalReplies int) {
	replies, err := app.client.GetTopicReplies(topicID, 1)
	if err != nil {
		app.tviewApp.QueueUpdateDraw(func() {
			app.topicDetailText += fmt.Sprintf("\n"+colorError, err.Error())
			app.topicDetail.SetText(app.topicDetailText)
		})
		return
	}

	app.allRepliesCache = replies

	app.tviewApp.QueueUpdateDraw(func() {
		app.topicDetailText = strings.TrimSuffix(app.topicDetailText, formatLoadingReplies)
		app.appendReplies(replies, 1)
		app.updateReplyNavigation(totalReplies)
		app.topicDetail.SetText(app.topicDetailText)
		app.updateTopicInfoBar(app.currentTopic)
	})
}

// loadMoreReplies loads the next page of replies
func (app *App) loadMoreReplies() {
	if app.currentTopic == nil || app.loadingReplies {
		return
	}

	app.loadingReplies = true
	app.infoBar.SetText(fmt.Sprintf(formatLoadingPage,
		truncateString(app.currentTopic.Title, 40), app.repliesPage))

	go func() {
		replies, err := app.client.GetTopicReplies(app.currentTopicID, app.repliesPage)
		if err != nil {
			app.tviewApp.QueueUpdateDraw(func() {
				app.loadingReplies = false
				app.topicDetailText += fmt.Sprintf("\n"+colorError, err.Error())
				app.topicDetail.SetText(app.topicDetailText)
				app.infoBar.SetText(fmt.Sprintf(formatTopic,
					truncateString(app.currentTopic.Title, 40), app.currentTopic.Replies))
			})
			app.repliesPage--
			return
		}

		if len(replies) == 0 {
			app.hasMoreReplies = false
			app.allRepliesLoaded = true
			app.repliesPage--
			app.tviewApp.QueueUpdateDraw(func() {
				app.loadingReplies = false
				app.topicDetailText += "\n" + formatNoMoreReplies
				app.topicDetail.SetText(app.topicDetailText)
				app.infoBar.SetText(fmt.Sprintf(formatTopic+" (last page)",
					truncateString(app.currentTopic.Title, 40), app.currentTopic.Replies, app.repliesPage))
			})
			return
		}

		app.allRepliesCache = append(app.allRepliesCache, replies...)

		if len(replies) < app.repliesPerPage {
			app.hasMoreReplies = false
			app.allRepliesLoaded = true
		}

		app.tviewApp.QueueUpdateDraw(func() {
			app.loadingReplies = false
			app.appendReplies(replies, app.repliesPage)

			// Remove previous navigation message
			app.removeNavigationMessage()

			if app.allRepliesLoaded {
				app.topicDetailText += "\n" + formatLastPage
			} else {
				app.topicDetailText += fmt.Sprintf("\n"+formatLoadedReplies,
					len(app.allRepliesCache), app.currentTopic.Replies)
			}

			app.topicDetail.SetText(app.topicDetailText)
			app.infoBar.SetText(fmt.Sprintf(formatTopic+" (loaded %d)",
				truncateString(app.currentTopic.Title, 40), app.currentTopic.Replies,
				app.repliesPage, len(app.allRepliesCache)))
		})
	}()
}

// appendReplies appends replies to the topic text starting from a page number
func (app *App) appendReplies(replies []*api.Reply, page int) {
	startNum := (page-1)*app.repliesPerPage + 1
	for i, reply := range replies {
		app.topicDetailText += fmt.Sprintf(replySeparator, startNum+i, reply.Member.Username)
		replyContent := htmlToText(reply.ContentRendered)
		if replyContent == "" {
			replyContent = htmlToText(reply.Content)
		}
		app.topicDetailText += fmt.Sprintf("%s\n", replyContent)
	}
}

// removeNavigationMessage removes previous navigation messages
func (app *App) removeNavigationMessage() {
	suffixes := []string{
		"\n" + formatLastPage,
		"\n" + formatNoMoreReplies,
	}
	for _, suffix := range suffixes {
		if strings.HasSuffix(app.topicDetailText, suffix) {
			app.topicDetailText = strings.TrimSuffix(app.topicDetailText, suffix)
			return
		}
	}
}

// updateReplyNavigation updates navigation message after first load
func (app *App) updateReplyNavigation(totalReplies int) {
	if len(app.allRepliesCache) < app.repliesPerPage {
		app.hasMoreReplies = false
		app.allRepliesLoaded = true
		app.topicDetailText += "\n" + formatLastPage
	} else {
		app.topicDetailText += fmt.Sprintf("\n"+formatLoadedReplies, len(app.allRepliesCache), totalReplies)
	}
}

// updateTopicInfoBar updates the info bar for topic detail view
func (app *App) updateTopicInfoBar(topic *api.Topic) {
	app.infoBar.SetText(fmt.Sprintf(formatTopic,
		truncateString(topic.Title, 40), topic.Replies, app.repliesPage))
}
