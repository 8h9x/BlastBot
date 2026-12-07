package main

import (
	"flag"
	"log"
	"runtime"

	"github.com/8h9x/BlastBot/internal/cache"
	"github.com/8h9x/BlastBot/pkg/fortniteapicom"
)

func main() {
	var purgeCache bool
	flag.BoolVar(&purgeCache, "purge", false, "Delete existing cache and redownload all images from server")
	flag.Parse()

	log.Println(purgeCache)

	fnAPIClient := fortniteapicom.New()

	err := fnAPIClient.PreloadCache()
	if err != nil {
		log.Fatal(err)
	}

	cosmetics := fnAPIClient.GetBRCosmetics()

	log.Println(cosmetics)

	switch runtime.GOOS {
	case "linux":
	case "freebsd":
		log.Println("Linux/FreeBSD", cache.CACHE_FOLDER_LINUX)
	case "darwin":
		log.Println("macOS", cache.CACHE_FOLDER_DARWIN)
	case "windows":
		log.Println("Windows", cache.CACHE_FOLDER_WINDOWS)
	default:
		log.Println("unknown OS:", runtime.GOOS)
	}
}
