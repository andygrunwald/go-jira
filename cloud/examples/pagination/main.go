package main

import (
	"context"
	"fmt"

	jira "github.com/andygrunwald/go-jira/v2/cloud"
)

// GetAllIssues will implement pagination of api and get all the issues.
// Jira API has limitation as to maxResults it can return at one time.
// You may have usecase where you need to get all the issues according to jql
// This is where this example comes in.
// If you don't need control over the single pages, have a look at client.Issue.SearchPages.
func GetAllIssues(client *jira.Client, searchString string) ([]jira.Issue, error) {
	var issues []jira.Issue
	opt := &jira.SearchOptionsV2{
		MaxResults: 100,
	}

	for {
		chunk, resp, err := client.Issue.Search(context.Background(), searchString, opt)
		if err != nil {
			return nil, err
		}
		issues = append(issues, chunk...)

		// The last page has no token
		if resp.NextPageToken == "" {
			return issues, nil
		}
		opt.NextPageToken = resp.NextPageToken
	}
}

func main() {
	tp := jira.BasicAuthTransport{
		Username: "<username>",
		APIToken: "<api-token>",
	}
	jiraClient, err := jira.NewClient("https://go-jira-opensource.atlassian.net/", tp.Client())
	if err != nil {
		panic(err)
	}

	jql := "type = Bug and Status NOT IN (Resolved)"
	fmt.Printf("Usecase: Running a JQL query '%s'\n", jql)

	issues, err := GetAllIssues(jiraClient, jql)
	if err != nil {
		panic(err)
	}
	fmt.Println(issues)
}
