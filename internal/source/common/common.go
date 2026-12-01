package common

import (
	"context"
	"crypto/x509"

	"github.com/bl4ko/netbox-ssot/internal/logger"
	"github.com/bl4ko/netbox-ssot/internal/netbox/inventory"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/parser"
)

type Source interface {
	Init() error
	Sync(*inventory.NetboxInventory) error
}

type Config struct {
	Logger         *logger.Logger
	SourceConfig   *parser.SourceConfig
	CustomCertPool *x509.CertPool
	SourceNameTag  *objects.Tag
	SourceTypeTag  *objects.Tag
	Ctx            context.Context //nolint:containedctx
	CAFile         string
}

func (c Config) GetSourceTags() []*objects.Tag {
	return []*objects.Tag{c.SourceNameTag, c.SourceTypeTag}
}
