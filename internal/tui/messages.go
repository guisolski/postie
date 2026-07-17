package tui

import (
	"github.com/gsolski/postie/internal/model"
)

type (
	// responseMsg carries a completed HTTP response back to the update loop.
	responseMsg struct {
		resp *model.Response
	}

	// errMsg reports a failure from an asynchronous command.
	errMsg struct {
		err error
	}

	// statusMsg sets a transient status line message.
	statusMsg struct {
		text string
	}

	// dataLoadedMsg delivers collections, environments and history loaded from
	// the store at startup.
	dataLoadedMsg struct {
		collections []*model.Collection
		envs        []*model.Environment
		history     []*model.HistoryEntry
	}
)

func (e errMsg) Error() string { return e.err.Error() }
