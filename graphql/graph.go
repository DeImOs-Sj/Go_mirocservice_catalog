package main

type Server struct {
	accountClient *account.Client
	catalogClient *catalog.Client
	orderClient   *order.Client
}

func NewGraphQLServer(accountUrl, catalogUrl, orderUrl string) (*Server, error) {

	accountClient, error := account.NewClient(accountUrl)
	if error != nil {
		return nil, error
	}
	catalogClient, error := catalog.NewClient(catalogUrl)
	if error != nil {
		accountClient.Close()
		return nil, error
	}
	orrderClient, error := order.NewClient(orderUrl)
	if error != nil {
		accountClient.Close()
		catalogClient.Close()

		return nil, error
	}

	return &Server{
		accountClient, catalogClient, orrderClient,
	}, nil

}
