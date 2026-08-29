// Package hostnative is the executable assembly point for host-native
// implementations linked into this aiki command. The language/runtime remains
// machine-neutral; concrete implementations register here solely so composition
// can bind them once to direct callables.
package hostnative

import _ "aiki/experiments/005-pdp11-40/hostnative/pdp11"
