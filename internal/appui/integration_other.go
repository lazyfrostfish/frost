//go:build !windows

package appui

import "errors"

var errIntegrationUnsupported = errors.New("系统集成仅支持 Windows")

func installExplorerMenu() error      { return errIntegrationUnsupported }
func removeExplorerMenu() error       { return errIntegrationUnsupported }
func explorerMenuInstalled() bool     { return false }
func installFileAssociations() error  { return errIntegrationUnsupported }
func removeFileAssociations() error   { return errIntegrationUnsupported }
func fileAssociationsInstalled() bool { return false }
func openSystemDefaultApps() error    { return errIntegrationUnsupported }
