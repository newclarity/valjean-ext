// Package vjext is what an extension of Valjean, the WordPress to Hugo
// converter, is written against.
//
// An extension is a Go type with a Manifest. It converts shortcodes when it is
// also a ShortcodeConverter, and adds commands when it is also a CommandRunner.
// The same type can reach Valjean three ways:
//
//   - plugin: a program whose main calls vjplugin.Serve
//   - exec: a program whose main calls vjexec.Serve
//   - import: a package whose init calls Register, compiled into a custom
//     Valjean
//
// Every message is JSON, described by the files in schemas/, so an exec
// program can be written in any language.
//
//stability:none
package vjext
