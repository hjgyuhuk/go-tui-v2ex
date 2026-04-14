package main

import (
	"go-tui-v2ex/api"
	"go-tui-v2ex/config"

	"github.com/rivo/tview"
)

// App holds the application state
type App struct {
	tviewApp *tview.Application
	pages    *tview.Pages
	client   *api.Client

	// UI components
	mainMenu    *tview.List
	nodeInput   *tview.InputField
	topicsList  *tview.List
	topicDetail *tview.TextView
	helpText    *tview.TextView
	infoBar     *tview.TextView

	// State
	currentView    string
	currentPage    int
	currentTopicID int
	currentTopic   *api.Topic
	nodeName       string
	topicMode      string

	// Pagination
	topicsPerPage  int
	repliesPerPage int
	allTopicsCache []*api.TopicListItem

	// Replies
	repliesPage      int
	hasMoreReplies   bool
	allRepliesLoaded bool
	loadingReplies   bool
	topicDetailText  string
	allRepliesCache  []*api.Reply

	// Favorites
	favorites []string
}

// NewApp creates a new TUI application
func NewApp(token string) *App {
	app := &App{
		tviewApp:       tview.NewApplication(),
		pages:          tview.NewPages(),
		client:         api.NewClient(token),
		currentView:    viewMainMenu,
		currentPage:    1,
		topicsPerPage:  defaultTopicsPerPage,
		repliesPerPage: defaultRepliesPerPage,
	}

	app.loadFavoritesFromConfig()
	app.setupUI()
	return app
}

// Run starts the application
func (app *App) Run() error {
	return app.tviewApp.SetRoot(app.pages, true).Run()
}

// loadFavoritesFromConfig loads favorites from config file
func (app *App) loadFavoritesFromConfig() {
	cfg, err := config.LoadConfig()
	if err == nil && len(cfg.Favorites) > 0 {
		app.favorites = cfg.Favorites
	}
}

// switchView switches the current view and updates UI
func (app *App) switchView(viewName string) {
	app.currentView = viewName
}

// showError displays an error message in the topics list
func (app *App) showError(err error) {
	app.tviewApp.QueueUpdateDraw(func() {
		app.topicsList.Clear()
		app.topicsList.AddItem("Error: "+err.Error(), "", 0, nil)
	})
}

// showLoading displays a loading message in the topics list
func (app *App) showLoading() {
	app.topicsList.Clear()
	app.topicsList.AddItem("Loading...", "", 0, nil)
}
