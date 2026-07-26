package authorization

type ResourcePolicy struct {
	service *Service
}

func NewResourcePolicy(service *Service) *ResourcePolicy {
	return &ResourcePolicy{service: service}
}

func (p *ResourcePolicy) CanManageOwnedResource(userID int, ownerID int) bool {
	return userID == ownerID
}
