# lazy


macOS users can install youtube-dl with Homebrew:

```
brew install youtube-dl
brew install ffmpeg
```

To download mp3 

```go run lazy.go -u [URL]```

The link can also be passed without `-u`:

```go run lazy.go [URL]```

Files are saved to `~/Downloads/mp3` by default. Use `-o` to choose another folder:

```go run lazy.go -o ~/Music -u [URL]```
