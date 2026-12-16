# Plugins

A plugin is a program that a template calls. Use a plugin for work that the
template functions cannot do. The function is
[`plugin`](templating-language.md#plugin):

```text
{{ key "app/settings" | plugin "remove-private" }}
```

## Rules for a plugin

- The name is a path or the name of a program in a directory of `PATH`. No shell
  runs the plugin.
- Each argument of the function is one argument of the plugin. The piped text is
  the last argument.
- Miso Template removes the spaces and the new lines at the start and the end of
  each argument. It does not give an empty argument to the plugin. So the plugin
  must also work without an argument.
- The plugin writes its result to the standard output. Write errors to the
  standard error output. Miso Template shows them only when the plugin fails.
- The exit code must be 0. With a different exit code, the template has an error.
- The plugin must stop in 30 seconds.
- Miso Template runs the plugin in each render of the template. It does not run
  the plugin before it has the data for the arguments.

> [!WARNING]
> A plugin has the same permissions as Miso Template, and its arguments can
> contain secrets. Other users of the computer can see the arguments in the
> process list. Use only plugins that you trust. To block all plugins, add
> `plugin` to `function_denylist`.

## Example

This plugin removes each JSON key that starts with `_`:

```python
#!/usr/bin/env python3
import json
import sys

text = sys.argv[1] if len(sys.argv) > 1 else "{}"
data = json.loads(text)
print(json.dumps({k: v for k, v in data.items() if not k.startswith("_")}))
```
