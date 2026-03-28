package helpers

import (
	"errors"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/ec2"
	"github.com/aws/aws-sdk-go/service/iam"
)

type TerraformHelper struct {
	ec2Client *ec2.EC2
	iamClient *iam.IAM
}

func NewTerraformHelper() (*TerraformHelper, error) {
	sess, err := session.NewSession(&aws.Config{Region: aws.String("us-east-1")}, nil)
	if err!= nil {
		return nil, err
	}

	ec2Client := ec2.New(sess)
	iamClient := iam.New(sess)

	return &TerraformHelper{
		ec2Client: ec2Client,
		iamClient: iamClient,
	}, nil
}

func (t *TerraformHelper) GetInstanceIDsFromTags(instanceName string) ([]string, error) {
	params := &ec2.DescribeInstancesInput{
		Filters: []*ec2.Filter{
			{
				Name: aws.String("tag:Name"),
				Values: []*string{
					aws.String(instanceName),
				},
			},
		},
	}

	resp, err := t.ec2Client.DescribeInstances(params)
	if err!= nil {
		return nil, err
	}

	instanceIDs := make([]string, 0)
	for _, reservation := range resp.Reservations {
		for _, instance := range reservation.Instances {
			instanceIDs = append(instanceIDs, *instance.InstanceId)
		}
	}

	return instanceIDs, nil
}

func (t *TerraformHelper) GetInstanceTags(instanceID string) (map[string]string, error) {
	params := &ec2.DescribeInstancesInput{
		InstanceIds: []*string{
			aws.String(instanceID),
		},
	}

	resp, err := t.ec2Client.DescribeInstances(params)
	if err!= nil {
		return nil, err
	}

	tags := make(map[string]string)
	for _, instance := range resp.Reservations[0].Instances {
		for _, tag := range instance.Tags {
			tags[*tag.Key] = *tag.Value
		}
	}

	return tags, nil
}

func (t *TerraformHelper) GetEC2InstanceArn(instanceID string) (string, error) {
	params := &ec2.DescribeInstancesInput{
		InstanceIds: []*string{
			aws.String(instanceID),
		},
	}

	resp, err := t.ec2Client.DescribeInstances(params)
	if err!= nil {
		return "", err
	}

	return *resp.Reservations[0].Instances[0].InstanceId, nil
}

func (t *TerraformHelper) GetIAMRoleArn(roleName string) (string, error) {
	params := &iam.GetRoleInput{
		RoleName: aws.String(roleName),
	}

	resp, err := t.iamClient.GetRole(params)
	if err!= nil {
		return "", err
	}

	return *resp.Role.Arn, nil
}

func (t *TerraformHelper) GetEC2SecurityGroupArn(groupName string) (string, error) {
	params := &ec2.DescribeSecurityGroupsInput{
		Filters: []*ec2.Filter{
			{
				Name: aws.String("group-name"),
				Values: []*string{
					aws.String(groupName),
				},
			},
		},
	}

	resp, err := t.ec2Client.DescribeSecurityGroups(params)
	if err!= nil {
		return "", err
	}

	return *resp.SecurityGroups[0].GroupId, nil
}

func GetFilesInDirectory(directory string) ([]string, error) {
	files, err := ioutil.ReadDir(directory)
	if err!= nil {
		return nil, err
	}

	var fileNames []string
	for _, file := range files {
		if file.IsDir() {
			continue
		}
		fileNames = append(fileNames, file.Name())
	}

	return fileNames, nil
}

func GetFileContent(file string) ([]byte, error) {
	return ioutil.ReadFile(file)
}

func GetRelativePath(absPath, baseDir string) string {
	return filepath.Rel(baseDir, absPath)
}

func IsFileExists(file string) bool {
	_, err := os.Stat(file)
	return err == nil
}

func ExtractValueFromJSONString(jsonStr string, key string) (string, error) {
	re := regexp.MustCompile(fmt.Sprintf(`%s": "([^"]*)"`, key))
	match := re.FindStringSubmatch(jsonStr)
	if len(match) > 1 {
		return match[1], nil
	}
	return "", errors.New("failed to extract value")
}

func SplitString(s, sep string) []string {
	return strings.Split(s, sep)
}