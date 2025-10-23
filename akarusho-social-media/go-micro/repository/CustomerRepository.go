package repository

import (
	"fmt"
	"go-micro/config"
	"go-micro/model"
	"gorm.io/gorm"
)

type CustomerRepository struct {
	DB *gorm.DB
}

func NewCustomerRepository() (*CustomerRepository, error) {
	if config.DB == nil {
		return nil, fmt.Errorf("database connection not established")
	}

	return &CustomerRepository{DB: config.DB}, nil
}

func (r *CustomerRepository) CreateCustomer(customer *model.Customer) error {
	return r.DB.Create(customer).Error
}

func (r *CustomerRepository) GetAllCustomers() ([]model.Customer, error) {
	var customers []model.Customer
	if err := r.DB.Find(&customers).Error; err != nil {
		return nil, err
	}
	return customers, nil
}

func (r *CustomerRepository) GetCustomerByID(id uint) (*model.Customer, error) {
	var customer model.Customer
	if err := r.DB.First(&customer, id).Error; err != nil {
		return nil, err
	}
	return &customer, nil
}

func (r *CustomerRepository) UpdateCustomer(customer *model.Customer) error {
	return r.DB.Save(customer).Error
}

func (r *CustomerRepository) DeleteCustomer(id uint) error {
	return r.DB.Delete(&model.Customer{}, id).Error
}
