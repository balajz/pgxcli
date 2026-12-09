package ui

import (
	"context"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/balajz/bubbline/editline"
	"github.com/stretchr/testify/require"
)

func TestModel_StaleSequenceTimeoutDoesNotResetExecutingState(t *testing.T) {
	m := &Model{
		state:      StateExecuting,
		pendingSeq: 7,
	}

	m.Update(seqTimeoutMsg{seq: 7})

	require.Equal(t, StateExecuting, m.state)
}

func TestModel_SequenceTimeoutResetsPendingState(t *testing.T) {
	m := &Model{
		state:      StatePendingClear,
		pendingSeq: 7,
	}

	m.Update(seqTimeoutMsg{seq: 7})

	require.Equal(t, StateInput, m.state)
}

func TestModel_SecondClearInvalidatesSequenceTimeout(t *testing.T) {
	m, err := New("", filepath.Join(t.TempDir(), "history"), "", "test", nil, nil)
	require.NoError(t, err)
	m.state = StatePendingClear
	m.pendingSeq = 7
	m.statusModel.Message = "Press ESC again to clear"

	_, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})

	require.Equal(t, StateInput, m.state)
	require.NotEqual(t, 7, m.pendingSeq)
	require.Empty(t, m.statusModel.Message)
	m.Update(seqTimeoutMsg{seq: 7})
	require.Equal(t, StateInput, m.state)
}

func TestModel_AbandoningPendingSequenceResetsStatus(t *testing.T) {
	m, err := New("", filepath.Join(t.TempDir(), "history"), "", "test", nil, nil)
	require.NoError(t, err)
	m.state = StatePendingQuit
	m.pendingSeq = 7
	m.statusModel.Message = "Press Ctrl+C again to quit"

	_, _ = m.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})

	require.Equal(t, StateInput, m.state)
	require.NotEqual(t, 7, m.pendingSeq)
	require.Empty(t, m.statusModel.Message)
	m.Update(seqTimeoutMsg{seq: 7})
	require.Equal(t, StateInput, m.state)
}

func TestModelInterruptKeepsPromptBusyUntilReady(t *testing.T) {
	ctx, interrupt := context.WithCancel(t.Context())
	defer interrupt()
	m, err := New("", filepath.Join(t.TempDir(), "history"), "", "test", nil, nil)
	require.NoError(t, err)
	m.state = StateExecuting
	m.isSpinning = true
	m.interrupt = interrupt

	_, cmd := m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	require.Nil(t, cmd)
	require.ErrorIs(t, ctx.Err(), context.Canceled)
	require.Equal(t, StateExecuting, m.state)
	require.True(t, m.isSpinning)

	_, cmd = m.Update(editline.InputCompleteMsg{})
	require.Nil(t, cmd)
	require.Equal(t, StateExecuting, m.state)

	m.Update(ReadyMsg{Prefix: "new prompt"})
	require.Equal(t, StateInput, m.state)
	require.False(t, m.isSpinning)
	require.Nil(t, m.interrupt)
	require.Equal(t, "new prompt", m.input.Prompt())
}

func TestReadyRestoresQueryInEditor(t *testing.T) {
	m, err := New("prompt", filepath.Join(t.TempDir(), "history"), "", "test", nil, nil)
	require.NoError(t, err)
	m.state = StateExecuting
	m.Update(ReadyMsg{PendingSQL: "SELECT\n  42"})
	require.Equal(t, StateInput, m.state)
	require.Equal(t, "SELECT\n  42\n", m.input.Value())
}
