package main

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

func TestNameTag(t *testing.T) {
	tags := []ec2types.Tag{
		{Key: aws.String("env"), Value: aws.String("prod")},
		{Key: aws.String("Name"), Value: aws.String("main-vpc")},
	}
	if got := nameTag(tags); got != "main-vpc" {
		t.Errorf("nameTag = %q, want main-vpc", got)
	}
	if got := nameTag(nil); got != "" {
		t.Errorf("nameTag(nil) = %q, want empty", got)
	}
}

func TestDash(t *testing.T) {
	if dash("") != "-" {
		t.Error(`dash("") should be "-"`)
	}
	if dash("x") != "x" {
		t.Error(`dash("x") should be "x"`)
	}
}
