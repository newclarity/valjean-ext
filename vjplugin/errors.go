//stability:none

package vjplugin

import "errors"

var errServerOnly = errors.New("vjplugin serves plugins; valjean is the client")
