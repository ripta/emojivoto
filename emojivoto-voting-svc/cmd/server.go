package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/buoyantio/emojivoto/emojivoto-voting-svc/api"
	"github.com/buoyantio/emojivoto/emojivoto-voting-svc/voting"

	"github.com/buoyantio/emojivoto/internal/tracing"
	grpcprom "github.com/grpc-ecosystem/go-grpc-middleware/providers/prometheus"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
)

var (
	grpcPort                   = os.Getenv("GRPC_PORT")
	promPort                   = os.Getenv("PROM_PORT")
	failureRateVar             = os.Getenv("FAILURE_RATE")
	failureRateFloat           = float64(0.0)
	artificialDelayVar         = os.Getenv("ARTIFICIAL_DELAY")
	artificialDelayDuration, _ = time.ParseDuration("0ms")
)

func main() {

	if grpcPort == "" {
		log.Fatalf("GRPC_PORT (currently [%s]) environment variable must me set to run the server.", grpcPort)
	}

	shutdownTracing, err := tracing.Init(context.Background(), "voting")
	if err != nil {
		log.Fatalf("Failed to set up tracing: %v", err)
	}

	poll := voting.NewPoll()

	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", grpcPort))
	if err != nil {
		panic(err)
	}

	errs := make(chan error, 1)

	if promPort != "" {
		// Start prometheus server
		go func() {
			log.Printf("Starting prom metrics on PROM_PORT=[%s]", promPort)
			http.Handle("/metrics", promhttp.Handler())
			err := http.ListenAndServe(fmt.Sprintf(":%s", promPort), nil)
			errs <- err
		}()
	}

	// Start grpc server
	go func() {
		srvMetrics := grpcprom.NewServerMetrics(grpcprom.WithServerHandlingTimeHistogram())
		prometheus.MustRegister(srvMetrics)
		grpcServer := grpc.NewServer(
			grpc.StatsHandler(otelgrpc.NewServerHandler()),
			grpc.ChainStreamInterceptor(srvMetrics.StreamServerInterceptor()),
			grpc.ChainUnaryInterceptor(srvMetrics.UnaryServerInterceptor()),
		)

		setFailureRateOrDefault(failureRateVar, &failureRateFloat)

		setArtificialDelayOrDefault(artificialDelayVar, &artificialDelayDuration)

		api.NewGrpServer(grpcServer, poll, float32(failureRateFloat), artificialDelayDuration)
		srvMetrics.InitializeMetrics(grpcServer)
		log.Printf("Starting grpc server on GRPC_PORT=[%s]", grpcPort)
		log.Printf("Using failureRate [%f] and artificialDelayDuration [%v]", failureRateFloat, artificialDelayDuration)
		err := grpcServer.Serve(lis)
		errs <- err
	}()

	// Catch shutdown
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGQUIT, syscall.SIGTERM)
		s := <-sig
		errs <- fmt.Errorf("caught signal %v", s)
	}()

	err = <-errs
	shutdownTracing()
	log.Fatal(err)
}

func setFailureRateOrDefault(failureRateVar string, failureRateFloat *float64) {
	if failureRateVar != "" {
		var err error
		*failureRateFloat, err = strconv.ParseFloat(failureRateVar, 32)
		if err != nil {
			log.Printf("Invalid value for FAILURE_RATE %v. Using %f instead", failureRateVar, *failureRateFloat)
		}

		if *failureRateFloat > 1.0 {
			log.Printf("FAILURE_RATE is set to %f. It should be a value between 0.0 and 1.0", *failureRateFloat)
		}
	}
}

func setArtificialDelayOrDefault(artificialDelayVar string, artificialDelayDuration *time.Duration) {
	if artificialDelayVar != "" {
		var err error
		*artificialDelayDuration, err = time.ParseDuration(artificialDelayVar)
		if err != nil {
			log.Printf("ParseDuration failed for %v using %v instead", artificialDelayVar, *artificialDelayDuration)
		}
	}
}
