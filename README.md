# valjean-ext

Write extensions for [Valjean](https://github.com/newclarity/valjean), which converts WordPress sites to Hugo. An extension can convert a WordPress plugin's shortcodes, add commands, or both.

Everything here is experimental: it can change in any release, and [CHANGELOG.md](CHANGELOG.md) says when it does.

## An extension in Go

```go
package main

import (
	"context"

	vjext "github.com/newclarity/valjean-ext"
	"github.com/newclarity/valjean-ext/vjplugin"
)

type Gallery struct{}

func (Gallery) Manifest() vjext.Manifest {
	return vjext.Manifest{
		Name:        "gallery",
		Version:     "v1.0.0",
		Description: "Turns [my_gallery] into a Hugo shortcode",
		Hooks:       []string{vjext.ShortcodeHook},
		Shortcodes:  []string{"my_gallery"},
	}
}

func (Gallery) ConvertShortcode(_ context.Context, req vjext.ShortcodeRequest) (vjext.ShortcodeResponse, error) {
	id := req.Attributes["id"]
	if id == "" {
		return vjext.Unchanged(), nil
	}
	return vjext.Markdown(`{{< gallery id="` + id + `" >}}`), nil
}

func main() {
	vjplugin.Serve(Gallery{})
}
```

The same type works three ways:

| Delivery | How | Good for |
|---|---|---|
| Plugin | `vjplugin.Serve` in `main` | Most extensions in Go |
| Program | `vjexec.Serve` in `main` | A command that needs the user's own terminal, such as a full-screen one |
| Compiled in | `vjext.Register` in `init` | Your own build of Valjean |

## Shortcodes

Valjean converts a shortcode itself first. Then each extension that names the shortcode in its manifest gets a request with the original shortcode, the output so far, the names of the converters that changed it, and the post's ID and type. It returns new output, or says it changes nothing. An error leaves the output as it was and shows the user a warning.

An extension gets data and returns data. Valjean does all the writing.

## Commands

A manifest can declare commands, with arguments, flags and subcommands. Valjean lists them in its help, reads the command line and calls `RunCommand`. Use the streams it passes, not `os.Stdin` and `os.Stdout`.

A command learns where the Hugo site is, and starts in the user's folder, only if the manifest declares `Needs.Site`.

## Without Go

Any program can be an extension. Valjean runs it with one word, sends JSON on standard input, and reads JSON from standard output, except while a command runs:

- `describe` prints the manifest, with the protocol versions the program speaks. It runs with no environment variables at all.
- `hook` reads a request, and prints the reply.
- `command` runs a command. It has the user's own input and output, so the request is in the environment variable `VALJEAN_REQUEST`.

[`schemas/`](schemas) has a JSON Schema for each message. A program that gets a protocol version it doesn't speak exits with code 76. The first line of a script must name its interpreter by its full path, such as `#!/usr/bin/python3`, because an extension gets no `PATH` unless it declares one.

## What the user sees

Before it installs an extension, Valjean shows its manifest: what it converts, which commands it adds, and why it goes online, uses the site's files or reads an environment variable. An extension gets only the environment variables it declares.

You sign your program, and each user decides whether to trust your public key. The key is your own: you don't need one from Valjean, nor an account or anyone's approval. Your signature proves that a program came from you and wasn't changed. It doesn't mean Valjean has reviewed it.

Make a key once. Keep it secret, and keep a backup somewhere encrypted, such as a password manager:

```bash
valjean plugin keygen author.key
```

Then sign each release, and ship the `.sig` file it writes beside the program:

```bash
valjean plugin sign --key author.key gallery
```

Publish your public key on your own site, so users can check they have the right one.

### If you lose your key, or someone steals it

Restore a lost key from your backup. Without one, or if the key was stolen, make a new key, sign your releases with it and publish the new public key. Say on your site that the old key is no longer good, and why.

Valjean refuses an update signed with a different key, so each user has to remove the extension, stop trusting the old key and start again with the new one:

```bash
valjean plugin remove gallery
```

```bash
valjean plugin untrust <old key>
```

```bash
valjean plugin trust --name "Ann Example" <new key>
```

```bash
valjean plugin add ./gallery
```

Until a user does that, their Valjean still accepts programs signed with the old key. You can't take a key back for them, so tell them quickly if yours was stolen.

## Versions

Valjean and an extension agree on the newest protocol version both speak, separately for `valjean.plugin` and `valjean.exec`. That number has nothing to do with your extension's own version. New optional fields don't change it, so ignore fields you don't know.

## Development

```bash
just test
```

Every exported symbol, message, protocol and text has a stability contract, in its doc comment or in `.go-stability/contracts.json`. A test fails when the code differs from the contracts or the schemas. `just lint` checks the contracts with [gostab](https://github.com/mikeschinkel/go-stability). Both run on every push. After a change you mean:

```bash
just contracts
```

## License

[MIT](LICENSE)
