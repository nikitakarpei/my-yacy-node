# reciprocalrank plugin configuration

`reciprocalrank` puts a result higher when more sources give it and when its place in them is
higher. Its `weights` change how much a source counts, where `1` is the default. For example:

```json
{"weights":{"ct":2}}
```
