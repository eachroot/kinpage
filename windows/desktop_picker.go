package main

import "github.com/egoist/mygo"

func (l *Library) choosePaths(options mygo.OpenDialogOptions) ([]string, error) {
	if l.pickPaths != nil {
		return l.pickPaths(options)
	}
	return mygo.Dialog.Open(options)
}
