package eks_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/eks"
)

func TestNodegroupCustomImage(t *testing.T) {
	for _, imageID := range []*string{nil, aws.String("cmi-1234ABCD")} {
		t.Run(aws.StringValue(imageID), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodPost {
					var body map[string]interface{}
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						t.Error(err)
					}
					value, present := body["imageId"]
					if present != (imageID != nil) || (present && value != *imageID) {
						t.Errorf("unexpected imageId: %v (present=%v)", value, present)
					}
				}
				w.Header().Set("Content-Type", "application/json")
				nodegroup := map[string]interface{}{}
				if imageID != nil {
					nodegroup["imageId"] = *imageID
				}
				json.NewEncoder(w).Encode(map[string]interface{}{"nodegroup": nodegroup})
			}))
			defer server.Close()
			client := eks.New(session.Must(session.NewSession(&aws.Config{
				Region:      aws.String("test"),
				Endpoint:    aws.String(server.URL),
				Credentials: credentials.NewStaticCredentials("test", "test", ""),
			})))
			input := &eks.CreateNodegroupInput{
				ClusterName: aws.String("cluster"), NodegroupName: aws.String("workers"),
				Subnets: []*string{aws.String("subnet-1234ABCD")},
			}
			if imageID != nil {
				input.SetImageId(*imageID)
			}
			created, err := client.CreateNodegroup(input)
			if err != nil {
				t.Fatal(err)
			}
			described, err := client.DescribeNodegroup(&eks.DescribeNodegroupInput{
				ClusterName: input.ClusterName, NodegroupName: input.NodegroupName,
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, nodegroup := range []*eks.Nodegroup{created.Nodegroup, described.Nodegroup} {
				if (nodegroup.ImageId == nil) != (imageID == nil) || aws.StringValue(nodegroup.ImageId) != aws.StringValue(imageID) {
					t.Fatalf("image ID not preserved: %v", nodegroup.ImageId)
				}
			}
		})
	}
}
