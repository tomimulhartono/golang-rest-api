package product

type Product struct {
	ID          int64  `gorm:"primaryKey" json:"id"`
	ProductName string `gorm:"type:varchar(300)" json:"product_name" binding:"required,max=300"`
	Description string `gorm:"type:text" json:"description" binding:"max=10000"`
}
