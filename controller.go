package main

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"fmt"
	"log"
	"strings"
	"time"
)

func reconcile(d Deployment, runtime ContainerRuntime) error {
	actual, err := runtime.List()
	if err != nil {
		return err
	}

	ownNames := []string{}

	for _, cur := range actual {
		if strings.HasPrefix(cur, "minik8s-deploy-nginx-") {
			ownNames = append(ownNames, cur)
		}
	}

	for i := len(ownNames); i > d.Replicas; i-- {
		err := runtime.Delete(ownNames[i-1])
		if err != nil {
			return err
		}
	}

	for i := 0; i < d.Replicas-len(ownNames); i++ {
		b := make([]byte, 16)
		_, _ = rand.Read(b)
		s := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b)

		candidateName := fmt.Sprintf("%s%s", "minik8s-deploy-nginx-", s)

		_, err := runtime.Create(candidateName, d.Image)
		if err != nil {
			return err
		}
	}

	return nil
}

func runController(
	ctx context.Context,
	store *Store,
	runtime ContainerRuntime,
) {
	ticker := time.NewTicker(2 * time.Second)

	go func() {
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				fmt.Println("Остановка горутины")
				return
			case <-ticker.C:
				cur_list := store.List()
				for _, dep := range cur_list {
					if dep.Name == "nginx" {

						if err := reconcile(dep, runtime); err != nil {
							log.Printf("err: %v", err)
						}
					}
				}
			}
		}
	}()
}
