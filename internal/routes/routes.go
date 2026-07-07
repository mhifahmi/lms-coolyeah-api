package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/mhifahmi/lms-coolyeah-api/internal/app"
	"github.com/mhifahmi/lms-coolyeah-api/internal/handler"
	"github.com/mhifahmi/lms-coolyeah-api/internal/middleware"
	"github.com/mhifahmi/lms-coolyeah-api/internal/repository"
	"github.com/mhifahmi/lms-coolyeah-api/internal/service"
)

func RegisterRoutes(
	router *gin.Engine,
	app *app.Application,
) {

	authRepository := repository.NewAuthRepository(app)
	dashboardRepo := repository.NewDashboardRepository(app.DB)
	leaveTypeRepository := repository.NewLeaveTypeRepository(app.DB)
	leaveRequestRepo := repository.NewLeaveRequestRepository(app.DB)
	leaveBalanceRepo := repository.NewLeaveBalanceRepository(app.DB)
	approvalLogRepo := repository.NewApprovalLogRepository(app.DB)
	employeeRepo := repository.NewEmployeeRepository(app.DB)
	masterRepository :=
		repository.NewMasterRepository(
			app.DB,
		)

	dashboardService := service.NewDashboardService(dashboardRepo)
	leaveTypeService := service.NewLeaveTypeService(leaveTypeRepository)
	leaveRequestService := service.NewLeaveRequestService(
		app.DB,
		leaveRequestRepo,
		leaveBalanceRepo,
		approvalLogRepo,
	)
	employeeService := service.NewEmployeeService(employeeRepo)
	masterService :=
		service.NewMasterService(
			masterRepository,
		)

	authHandler := handler.NewAuthHandler(authRepository)
	dashboardHandler := handler.NewDashboardHandler(dashboardService)
	leaveTypeHandler := handler.NewLeaveTypeHandler(leaveTypeService)
	leaveRequestHandler := handler.NewLeaveRequestHandler(leaveRequestService)
	employeeHandler := handler.NewEmployeeHandler(employeeService)
	masterHandler :=
		handler.NewMasterHandler(
			masterService,
		)

	api := router.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/login", authHandler.Login)
		}

		protected := api.Group("/")
		protected.Use(middleware.JWTMiddleware())
		{
			protected.GET("/profile", authHandler.Profile)
			protected.GET("/dashboard", dashboardHandler.GetDashboard)

			protected.GET("/leave-types", leaveTypeHandler.GetAll)
			protected.GET("/departments", masterHandler.GetDepartments)
			protected.GET("/positions", masterHandler.GetPositions)
			masters := protected.Group("/masters")
			{
				masters.GET("/leave-types", leaveTypeHandler.GetAll)
				masters.GET("/departments", masterHandler.GetDepartments)
				masters.GET("/positions", masterHandler.GetPositions)
			}

			leaveRequests := protected.Group("/leave-requests")
			{
				leaveRequests.POST("", leaveRequestHandler.Create)
				leaveRequests.GET("", leaveRequestHandler.GetLeaveRequests)
				leaveRequests.GET("/:id", leaveRequestHandler.GetDetail)

				// Employee
				leaveRequests.PUT("/:id/cancel", leaveRequestHandler.Cancel)

				// Admin
				leaveRequests.PUT("/:id/approve", leaveRequestHandler.Approve)
				leaveRequests.PUT("/:id/reject", leaveRequestHandler.Reject)
			}

			employees := protected.Group("/employees")
			{
				employees.GET("", employeeHandler.GetEmployees)
				employees.GET("/:id", employeeHandler.GetDetail)
				employees.POST("", employeeHandler.Create)
				employees.PUT("/:id", employeeHandler.Update)
				employees.PUT("/:id/status", employeeHandler.UpdateStatus)
			}
		}
	}

}
