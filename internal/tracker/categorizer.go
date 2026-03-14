package tracker

import "strings"

// Categorize determines if an activity is productive, distracted, or neutral
func Categorize(appName, windowTitle string) string {
	appName = strings.ToLower(appName)
	windowTitle = strings.ToLower(windowTitle)

	if isDistractingBrowserPattern(windowTitle) {
		return "distracted"
	}

	// Distractions - Social media, entertainment, gaming
	distractions := []string{
		"youtube", "netflix", "facebook", "instagram", "twitter", "reddit",
		"tiktok", "hulu", "disney+", "prime video", "twitch", "spotify",
		"apple music", "steam", "epic games", "discord", "whatsapp",
		"telegram", "snapchat", "pinterest", "9gag",
	}

	for _, d := range distractions {
		if strings.Contains(appName, d) || strings.Contains(windowTitle, d) {
			return "distracted"
		}
	}

	// Productive - Development tools, IDEs, productivity apps
	productive := []string{
		// IDEs & Code Editors
		"code", "vscode", "visual studio", "xcode", "android studio",
		"intellij", "pycharm", "webstorm", "goland", "phpstorm", "rubymine",
		"clion", "datagrip", "rider", "fleet", "cursor", "zed",
		"sublime", "atom", "brackets", "vim", "nvim", "neovim", "emacs",
		"kiro", "antigravity", "trae", "nova", "coda", "textmate",

		// Terminals
		"terminal", "iterm", "iterm2", "warp", "hyper", "alacritty", "kitty",

		// Browsers (when on productive sites)
		"github", "gitlab", "bitbucket", "stackoverflow", "stack overflow",
		"mdn", "developer.mozilla", "docs.", "documentation", "api reference",
		"dev.to", "medium", "hashnode", "aws console", "azure portal",
		"google cloud", "vercel", "netlify", "heroku", "digitalocean",

		// Productivity & Project Management
		"notion", "obsidian", "evernote", "onenote", "bear", "roam",
		"linear", "jira", "asana", "trello", "monday", "clickup",
		"basecamp", "todoist", "things", "omnifocus",

		// Communication (work-related)
		"slack", "zoom", "meet", "teams", "microsoft teams", "webex",
		"skype", "outlook", "mail", "thunderbird", "spark",

		// Design & Creative
		"figma", "sketch", "adobe xd", "invision", "framer", "principle",
		"photoshop", "illustrator", "after effects", "premiere",

		// Database & DevOps
		"tableplus", "sequel", "dbeaver", "postico", "mongodb compass",
		"docker", "kubernetes", "postman", "insomnia", "paw",

		// Other Dev Tools
		"git", "sourcetree", "tower", "fork", "gitkraken",
		"charles", "proxyman", "wireshark",
	}

	for _, p := range productive {
		if strings.Contains(appName, p) || strings.Contains(windowTitle, p) {
			return "productive"
		}
	}

	return "neutral"
}

func isDistractingBrowserPattern(windowTitle string) bool {
	xMarkers := []string{
		" / x",
		" - x",
		" | x",
		" on x",
		"x.com",
		"twitter.com",
		"x'te ",
		"x’te ",
		"x'ta ",
		"x’ta ",
	}
	for _, marker := range xMarkers {
		if strings.Contains(windowTitle, marker) {
			return true
		}
	}

	youTubeMarkers := []string{
		"youtube.com",
		"youtu.be",
		" - youtube",
		" / youtube",
		" | youtube",
	}
	for _, marker := range youTubeMarkers {
		if strings.Contains(windowTitle, marker) {
			return true
		}
	}

	return false
}
