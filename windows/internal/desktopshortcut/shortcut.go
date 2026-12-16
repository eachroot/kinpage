package desktopshortcut

import "errors"

// ErrOccupied means that the desktop already contains a different KinPage.lnk.
var ErrOccupied = errors.New("KinPage.lnk is already in use")
