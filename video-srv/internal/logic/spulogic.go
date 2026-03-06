package logic

import (
	"context"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"strconv"
	"strings"
	"video-srv/appconfig"
	"video-srv/internal/svc"
	"video-srv/model"
	"video-srv/video"

	"github.com/zeromicro/go-zero/core/logx"
)

type SpuLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSpuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SpuLogic {
	return &SpuLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *SpuLogic) Spu(in *video.SpuRequest) (*video.SpuResponse, error) {
	// todo: add your logic here and delete this line
	db := appconfig.DB
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	spuReq := in.Spu
	spuData := model.Spu{
		SpuId:   spuReq.SpuId,
		SpuName: spuReq.SpuName,
		Status:  1,
	}
	var spuModel model.Spu
	err := tx.Debug().Where("spu_id=?", spuReq.SpuId).First(&spuModel).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = tx.Debug().Create(&spuData).Error
		if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("spu创建失败%v", err)
		}
	} else if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("spu查询失败%v", err)
	} else {

		err = tx.Debug().Model(&spuModel).Updates(&spuData).Error
		if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("spu修改失败%v", err)
		}
		spuModel = spuData
	}
	for _, sku := range spuReq.SkuList {
		skuData := model.Sku{
			SkuId:   sku.SkuId,
			SpuId:   sku.SpuId,
			SkuName: sku.SkuName,
			Price:   float64(sku.Price),
			Stock:   int(sku.Stock),
			Status:  1,
		}
		var skuModel model.Sku
		err = tx.Debug().Where("sku_id=?", skuData.SkuId).First(&skuModel).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = tx.Debug().Create(&skuData).Error
			if err != nil {
				tx.Rollback()
				return nil, fmt.Errorf("sku创建失败%v", err)
			}
		} else if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("sku查询失败%v", err)
		} else {

			err = tx.Debug().Model(&skuModel).Updates(&skuData).Error
			if err != nil {
				tx.Rollback()
				return nil, fmt.Errorf("sku修改失败%v", err)
			}
			skuModel = skuData
		}
		var assoModel model.Association
		err = tx.Debug().Unscoped().Where("sku_id=?", sku.SkuId).Delete(&assoModel).Error
		if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("旧规格删除失败%v", err)
		}
		if sku.Association != nil && sku.Association.Association != nil {
			for name, value := range sku.Association.Association {
				var key model.SpecKey
				err = tx.Debug().Where("spec_key_name=?", name).First(&key).Error
				if errors.Is(err, gorm.ErrRecordNotFound) {
					sprintf := fmt.Sprintf("key:%v", strings.ReplaceAll(name, " ", "_"))
					specKey := model.SpecKey{
						SpecKeyId:   sprintf,
						SpecKeyName: name,
						Status:      1,
					}
					err = tx.Debug().Create(&specKey).Error
					if err != nil {
						tx.Rollback()
						return nil, fmt.Errorf("规格键创建失败%v", err)
					}
					key = specKey
				} else if err != nil {
					tx.Rollback()
					return nil, fmt.Errorf("规格键查询失败%v", err)
				}

				var valueModel model.SpecValue
				err = tx.Debug().Where("spec_value_name=?", value).First(&valueModel).Error
				if errors.Is(err, gorm.ErrRecordNotFound) {
					sprintf2 := fmt.Sprintf("value:%v", strings.ReplaceAll(value, " ", "_"))
					specValue := model.SpecValue{
						SpecValueId:   sprintf2,
						SpecKeyId:     key.SpecKeyId,
						SpecValueName: value,
						Status:        1,
					}
					err = tx.Debug().Create(&specValue).Error
					if err != nil {
						tx.Rollback()
						return nil, fmt.Errorf("规格值创建失败%v", err)
					}
					valueModel = specValue
				} else if err != nil {
					tx.Rollback()
					return nil, fmt.Errorf("规格值查询失败%v", err)
				}
				association := model.Association{
					SkuId:       skuData.SkuId,
					SpecKeyId:   key.SpecKeyId,
					SpecValueId: valueModel.SpecValueId,
				}

				err = tx.Debug().Create(&association).Error
				if err != nil {
					tx.Rollback()
					return nil, fmt.Errorf("关联关系创建失败%v", err)
				}
			}
		}
	}
	err = tx.Commit().Error
	if err != nil {
		return nil, fmt.Errorf("回滚失败%v", err)
	}

	atoi, err := strconv.Atoi(spuReq.SpuId)
	if err != nil {
		return nil, err
	}

	return &video.SpuResponse{
		SpiId: int64(atoi),
	}, nil
}
