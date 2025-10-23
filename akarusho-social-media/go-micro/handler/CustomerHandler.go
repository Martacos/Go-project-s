package handler

import (
	"context"
	"go-micro/model"
	"go-micro/proto"
	"go-micro/repository"
	"strconv"
)

type CustomerHandler struct {
	proto.UnimplementedCustomerServiceServer
	Repo *repository.CustomerRepository
}

func (h *CustomerHandler) CreateCustomer(ctx context.Context, req *proto.CreateCustomerRequest) (*proto.CreateCustomerResponse, error) {
	customer := &model.Customer{
		Name:  req.Name,
		Email: req.Email,
	}
	if err := h.Repo.CreateCustomer(customer); err != nil {
		return nil, err
	}
	return &proto.CreateCustomerResponse{
		Id:      string(customer.ID),
		Message: "Customer created successfully",
	}, nil
}

func (h *CustomerHandler) GetAllCustomers(ctx context.Context, req *proto.GetAllCustomersRequest) (*proto.GetAllCustomersResponse, error) {
	customers, err := h.Repo.GetAllCustomers()
	if err != nil {
		return nil, err
	}

	var customerList []*proto.Customer
	for _, c := range customers {
		customerList = append(customerList, &proto.Customer{
			Id:    strconv.Itoa(int(c.ID)),
			Name:  c.Name,
			Email: c.Email,
		})
	}

	return &proto.GetAllCustomersResponse{
		Customers: customerList,
	}, nil
}

func (h *CustomerHandler) GetCustomer(ctx context.Context, req *proto.GetCustomerRequest) (*proto.GetCustomerResponse, error) {
	id, err := strconv.ParseUint(req.Id, 10, 32)
	if err != nil {
		return nil, err
	}
	customer, err := h.Repo.GetCustomerByID(uint(id))
	if err != nil {
		return nil, err
	}
	return &proto.GetCustomerResponse{
		Customer: &proto.Customer{
			Id:    string(customer.ID),
			Name:  customer.Name,
			Email: customer.Email,
		},
	}, nil
}

func (h *CustomerHandler) UpdateCustomer(ctx context.Context, req *proto.UpdateCustomerRequest) (*proto.UpdateCustomerResponse, error) {
	id, err := strconv.ParseUint(req.Id, 10, 32)
	if err != nil {
		return nil, err
	}
	customer, err := h.Repo.GetCustomerByID(uint(id))
	if err != nil {
		return nil, err
	}
	customer.Name = req.Name
	customer.Email = req.Email
	if err := h.Repo.UpdateCustomer(customer); err != nil {
		return nil, err
	}
	return &proto.UpdateCustomerResponse{
		Message: "Customer updated successfully",
	}, nil
}

func (h *CustomerHandler) DeleteCustomer(ctx context.Context, req *proto.DeleteCustomerRequest) (*proto.DeleteCustomerResponse, error) {
	id, err := strconv.ParseUint(req.Id, 10, 32)
	if err != nil {
		return nil, err
	}
	if err := h.Repo.DeleteCustomer(uint(id)); err != nil {
		return nil, err
	}
	return &proto.DeleteCustomerResponse{
		Message: "Customer deleted successfully",
	}, nil
}
