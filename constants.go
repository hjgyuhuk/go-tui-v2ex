package main

// Application constants
const (
	defaultTopicsPerPage  = 20
	defaultRepliesPerPage = 20
	maxTitleLength        = 60
	nodeInputFieldWidth   = 30
)

// View names
const (
	viewMainMenu  = "mainMenu"
	viewNodeInput = "nodeInput"
	viewTopics    = "topics"
	viewDetail    = "detail"
)

// Page names
const (
	pageMainMenu  = "mainMenu"
	pageNodeInput = "nodeInput"
	pageTopics    = "topics"
	pageDetail    = "detail"
)

// Topic modes
const (
	modeHot       = "hot"
	modeLatest    = "latest"
	modeNode      = "node"
	modeFavorites = "favorites"
)

// Navigation text templates
const (
	navHelp         = "[yellow]Navigation:[white]  [green]Enter[white]: Open  [green]Esc[white]: Back  [green]Ctrl+C[white]: Quit  [green]h/l[white]: ←/→ Page  [green]r[white]: Refresh  [green]u/d[white]: PgUp/PgDn  [green]n[white]: Load more  [green]f[white]: Toggle favorite"
	mainMenuTitle   = "=== V2EX Forum Browser ==="
	searchNodeTitle = "[yellow]🔍 Search Node[white]"
	nodeInputLabel  = "Enter node name (e.g., python, go, programmer): "

	// Color templates
	colorLoading = "[yellow]Loading...[white]"
	colorError   = "[red]Error: %s[white]"
	colorNoData  = "No topics found"
)

// Menu items
const (
	menuHotTopics      = "🔥 Hot Topics"
	menuHotTopicsDesc  = "Browse trending topics"
	menuLatestTopics   = "✨ Latest Topics"
	menuLatestDesc     = "Browse the newest topics"
	menuFavorites      = "⭐ My Favorites"
	menuFavoritesDesc  = "Your favorite nodes"
	menuSearchNode     = "🔍 Search Node"
	menuSearchNodeDesc = "Enter a node name manually"
)

// Status bar formats
const (
	formatNodePage       = "[cyan]Node: %s[white] | Page: %d"
	formatHotTopics      = "[cyan]🔥 Hot Topics[white] | Page: %d/%d (%d total)"
	formatLatestTopics   = "[cyan]✨ Latest Topics[white] | Page: %d/%d (%d total)"
	formatFavorites      = "[cyan]⭐ My Favorites[white] | %d nodes"
	formatTopic          = "[cyan]Topic: %s[white] | [green]%d replies[white] | Page %d"
	formatLoadingTopic   = "[cyan]Loading topic %d...[white]"
	formatLoadingPage    = "[cyan]Topic: %s[white] | Loading replies page %d..."
	formatLoadedReplies  = "[cyan]--- Loaded %d/%d replies. Press 'n' to load more ---[white]"
	formatLastPage       = "[yellow]--- Last page of replies ---[white]"
	formatNoMoreReplies  = "[yellow]--- No more replies ---[white]"
	formatLoadingReplies = "[yellow]--- Loading replies... ---[white]\n"
)

// Reply separator format
const (
	replySeparator = "\n[yellow]--- Reply #%d by %s ---[white]\n"
)
