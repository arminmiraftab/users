package main

import (
	"context"
	"github.com/gin-gonic/gin"
	"log"
	"os"
	"os/signal"
	"sort"
	"sync"
	"syscall"
	"test/internal/application"
	"test/internal/domain"
	"test/internal/domain/model"
	"test/internal/domain/service"
	"test/internal/handler"
	"test/internal/infrastructure"
	"test/pkg/jsonloader"
	"time"
)

func main() {
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		dsn = "host=localhost user=postgres password=postgres dbname=test port=5432 sslmode=disable"
	}

	inputPath := "data/users.json"
	if p := os.Getenv("INPUT_PATH"); p != "" {
		inputPath = p
	}

	repo, err := infrastructure.NewUserRepository(dsn)
	if err != nil {
		log.Fatalf("failed to init repo: %v", err)
	}

	in, err := jsonloader.LoadInput(inputPath)
	if err != nil {
		log.Fatalf("load input: %v", err)
	}

	type uw struct {
		User  model.InputUser
		Addrs []model.InputAddress
		Count int
	}

	users := make([]uw, 0, len(in))
	for _, u := range in {
		addrs := u.Addresses
		users = append(users, uw{User: u, Addrs: addrs, Count: len(addrs)})
	}

	sort.Slice(users, func(i, j int) bool {
		return users[i].Count > users[j].Count
	})

	jobs := make(chan infrastructure.InputData, len(users))
	dbChan := make(chan infrastructure.InputData, 10)

	var dbWg sync.WaitGroup
	dbWg.Add(1)
	go func() {
		defer dbWg.Done()

		for item := range dbChan {
			tx := repo.DB().Begin()
			userEntity := model.User{
				ID:    item.User.ID,
				Name:  item.User.Name,
				Email: item.User.Email,
			}
			if err := repo.CreateOrUpdateUser(&userEntity); err != nil {
				log.Printf("db writer: user save err: %v", err)
				continue
			}
			if err := tx.
				Where(model.User{ID: userEntity.ID}).
				Assign(userEntity).
				FirstOrCreate(&userEntity).Error; err != nil {

				log.Printf("db writer: user save err: %v", err)
				tx.Rollback()
				continue
			}
			addrs := make([]model.Address, 0, len(item.Addresses))
			for _, a := range item.Addresses {
				addrs = append(addrs, model.Address{
					ID:      a.ID,
					UserID:  item.User.ID,
					Address: a.Address,
				})
			}
			log.Printf("db writer: saving %d addresses for user %d", len(addrs), addrs[0].UserID)

			if len(addrs) > 0 {
				if err := tx.Create(&addrs).Error; err != nil {
					log.Printf("db writer: address save err: %v", err)
					tx.Rollback()
					continue
				}
			}
			if err := tx.Commit().Error; err != nil {
				log.Printf("db writer: commit failed: %v", err)
				continue
			}

		}
	}()

	workerCount := 10
	var wg sync.WaitGroup
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for job := range jobs {
				if err := service.NewUserService().ValidateUser(&job.User); err != nil {
					log.Printf("worker %d: validation failed for user %d: %v", id, job.User.ID, err)
					continue
				}
				dbChan <- job
			}
		}(i)
	}

	for _, u := range users {
		jobs <- infrastructure.InputData{
			User:      u.User,
			Addresses: u.Addrs,
		}
	}
	close(jobs)
	wg.Wait()
	close(dbChan)
	dbWg.Wait()

	e := gin.Default()
	svc := *service.NewUserService()

	var userRepo domain.UserRepository = repo

	usecase := application.NewUserUsecase(userRepo, svc)
	h := handeler.NewUserHandler(usecase)

	e.POST("/users", h.CreateUserEndpoint)
	e.GET("/users/:id", h.GetUserEndpoint)

	go func() {
		if err := e.Run(":8080"); err != nil {
			log.Fatalf("server error: %v", err)
		}
	}()
	log.Println("Server started at :8080")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	_, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

}
