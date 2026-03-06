package model

import "gorm.io/gorm"

// 规格键
type SpecKey struct {
	gorm.Model
	SpecKeyId   string `gorm:"type:varchar(130);unique"` //规格键唯一id
	SpecKeyName string `gorm:"type:varchar(150)"`        //规格键名称
	Status      int    `gorm:"type:int"`                 //规格键状态
}

// 规格值
type SpecValue struct {
	gorm.Model
	SpecValueId   string `gorm:"type:varchar(130);unique"` //规格值唯一id
	SpecKeyId     string `gorm:"type:varchar(130)"`        //规格键id
	SpecValueName string `gorm:"type:varchar(150)"`        //规格值名称
	Status        int    `gorm:"type:int"`                 //规格值状态
}

// spu
type Spu struct {
	gorm.Model
	SpuId   string `gorm:"type:varchar(130);unique"` //Spu唯一id
	SpuName string `gorm:"type:varchar(150)"`        //spu名称
	Status  int    `gorm:"type:int"`                 //spu状态
}

// sku
type Sku struct {
	gorm.Model
	SkuId   string  `gorm:"type:varchar(150);unique"` //sku唯一id
	SpuId   string  `gorm:"type:varchar(150)"`        //spuId
	SkuName string  `gorm:"type:varchar(150)"`        //sku名称
	Price   float64 `gorm:"type:decimal(10,2)"`       //价格
	Stock   int     `gorm:"type:int"`                 //库存
	Status  int     `gorm:"type:int"`                 //状态
}

// sku关联规格表
type Association struct {
	gorm.Model
	SkuId       string `gorm:"type:varchar(120)"` //skuId
	SpecKeyId   string `gorm:"type:varchar(120)"` //规格键id
	SpecValueId string `gorm:"type:varchar(120)"` //规格值id
}
