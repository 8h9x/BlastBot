package fortniteapicom

import (
	"context"
	"strings"

	"github.com/8h9x/fortniteapicom"
)

type Client struct {
	restClient *fortniteapicom.Client
	cosmetics  map[string]fortniteapicom.BRCosmetic
	nameMap    map[string]string
}

func New() *Client {
	return &Client{
		restClient: fortniteapicom.NewClient(),
		cosmetics:  make(map[string]fortniteapicom.BRCosmetic),
		nameMap:    make(map[string]string),
	}
}

func (c *Client) PreloadCache() error {
	cosmetics, err := c.restClient.GetBRCosmeticsList(context.Background())
	if err != nil {
		return err
	}

	for _, item := range cosmetics {
		c.cosmetics[strings.ToLower(item.ID)] = item
		c.nameMap[strings.ToLower(item.Name)] = strings.ToLower(item.ID)
	}

	return nil
}

func (c *Client) GetBRCosmetics() map[string]fortniteapicom.BRCosmetic {
	return c.cosmetics
}

func (c *Client) GetBRCosmeticByID(id string) (fortniteapicom.BRCosmetic, error) {
	lowerID := strings.ToLower(id)

	if _, ok := c.cosmetics[lowerID]; !ok {
		cosmetic, err := c.restClient.GetBRCosmeticByID(context.Background(), id)
		if err != nil {
			return fortniteapicom.BRCosmetic{}, err
		}

		c.cosmetics[lowerID] = cosmetic
	}

	return c.cosmetics[lowerID], nil
}

func (c *Client) GetBRCosmeticByName(name string) (fortniteapicom.BRCosmetic, error) {
	if id, ok := c.nameMap[strings.ToLower(name)]; !ok {
		cosmetic, err := c.GetBRCosmeticByID(id)
		if err != nil {
			return fortniteapicom.BRCosmetic{}, err
		}

		c.nameMap[strings.ToLower(cosmetic.Name)] = cosmetic.ID

		return cosmetic, nil
	} else {
		cosmetic, err := c.restClient.SearchBRCosmetic(
			context.Background(),
			fortniteapicom.NewCosmeticSearchOptions().
				WithName(name),
		)
		if err != nil {
			return fortniteapicom.BRCosmetic{}, err
		}

		c.nameMap[strings.ToLower(cosmetic.Name)] = cosmetic.ID

		return cosmetic, nil
	}
}
