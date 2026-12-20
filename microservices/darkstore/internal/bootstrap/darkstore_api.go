package bootstrap

import (
	"darkstore/internal/services/darkstore"
	api "darkstore/internal/transport/grpc"
)

func InitDarkStoreAPI(darkstoreService *darkstore.Service) *api.DarkStoreAPI {
	return api.NewDarkStoreServer(darkstoreService)
}
