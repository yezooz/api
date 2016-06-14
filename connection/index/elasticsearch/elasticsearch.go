package elasticsearch

import (
	"github.com/mattbaird/elastigo/lib"
	"github.com/yezooz/api/connection"
)

type Elasticsearch struct {
	Connection *elastigo.Conn
}

func NewElasticsearch() *Elasticsearch {
	return &Elasticsearch{
		Connection: connection.NewConnector().GetES(),
	}
}
