package usecase

import (
	"net/http"
	"pos/app/core/errcode"
	"pos/app/data/repositories"
	"pos/app/domain/request"
	"time"

	"github.com/gin-gonic/gin"
)

func GetOrderItemDetailsByProductId(orderEntity repositories.IOrder) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// The POS app sends no range: it reads every Line up to now. Gin's
		// `required` does not fail on a missing struct-typed date, so the
		// missing end is caught by its zero value, not by the bind error.
		req := request.GetOrderRange{}
		if err := ctx.ShouldBindQuery(&req); err != nil || req.EndDate.IsZero() {
			req.EndDate = request.NewFlexibleTime(time.Now())
		}
		productId := ctx.Param("productId")
		result, err := orderEntity.GetOrderItemOrderDetailsByProductId(productId, ctx.GetString("BranchId"), req)
		if err != nil {
			errcode.AbortLookup(ctx, err, errcode.OR_BAD_REQUEST_002)
			return
		}
		ctx.JSON(http.StatusOK, result)
	}
}
