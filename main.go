package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"cloud.google.com/go/storage"
	"github.com/aronipurwanto/gcs-crud/config"
	"github.com/aronipurwanto/gcs-crud/gcs"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	// LOAD CONFIG
	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatal("failed load config:", err)
	}

	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	ctx := context.Background()

	// INIT GCS CLIENT
	gcsClient, err := gcs.New(
		ctx,
		cfg.GoogleCloudService.ProjectID,
		cfg.GoogleCloudService.BucketName,
	)
	if err != nil {
		e.Logger.Fatal(err)
	}
	defer gcsClient.Close()

	// UPLOAD
	e.POST("/files", func(c echo.Context) error {
		file, err := c.FormFile("file")
		if err != nil {
			return c.JSON(http.StatusBadRequest, echo.Map{
				"error": err.Error(),
			})
		}

		src, err := file.Open()
		if err != nil {
			return err
		}
		defer src.Close()

		ctx, cancel := context.WithTimeout(c.Request().Context(), 30*time.Second)
		defer cancel()

		objectName, err := gcsClient.Upload(ctx, file.Filename, src)
		if err != nil {
			return err
		}

		return c.JSON(http.StatusOK, echo.Map{
			"message":      "upload success",
			"object_name":  objectName,
			"download_url": "/files/" + objectName,
		})
	})

	// DOWNLOAD
	e.GET("/files/:name", func(c echo.Context) error {
		name := c.Param("name")

		ctx, cancel := context.WithTimeout(c.Request().Context(), 30*time.Second)
		defer cancel()

		reader, err := gcsClient.Download(ctx, name)
		if err != nil {
			// ⬇️ HANDLE ERROR DENGAN BENAR
			if err == storage.ErrObjectNotExist {
				return c.JSON(http.StatusNotFound, echo.Map{
					"error": "file not found",
					"file":  name,
				})
			}

			c.Logger().Error("download error:", err)
			return c.JSON(http.StatusInternalServerError, echo.Map{
				"error": "failed to download file",
			})
		}
		defer reader.Close()

		return c.Stream(
			http.StatusOK,
			"application/octet-stream",
			reader,
		)
	})

	// DELETE
	e.DELETE("/files/:name", func(c echo.Context) error {
		name := c.Param("name")

		ctx, cancel := context.WithTimeout(c.Request().Context(), 30*time.Second)
		defer cancel()

		if err := gcsClient.Delete(ctx, name); err != nil {
			return err
		}

		return c.JSON(http.StatusOK, echo.Map{
			"message": "delete success",
			"file":    name,
		})
	})

	e.Logger.Fatal(e.Start(":8080"))
}
