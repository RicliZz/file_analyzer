package server

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/RicliZz/file_analyzer/internal/analyzer"
	pb "github.com/RicliZz/file_analyzer/internal/gen"
	"github.com/RicliZz/file_analyzer/internal/rules"
	_ "github.com/RicliZz/file_analyzer/internal/rules"
)

type Server struct {
	pb.UnimplementedValidatorServiceServer
}

func (s *Server) Validate(ctx context.Context, req *pb.ValidateInput) (*pb.ValidateOutput, error) {
	config, err := parse(req.Config, req.Format)
	if err != nil {
		return nil, err
	}

	findings := analyzer.Analyze(config)
	return &pb.ValidateOutput{
		Findings: toProto(findings),
	}, nil
}

func parse(data []byte, format pb.Format) (map[string]interface{}, error) {
	var config map[string]interface{}

	switch format {
	case pb.Format_FORMAT_JSON:
		return config, json.Unmarshal(data, &config)
	case pb.Format_FORMAT_YAML:
		return config, yaml.Unmarshal(data, &config)
	default:
		if err := json.Unmarshal(data, &config); err == nil {
			return config, nil
		}
		if err := yaml.Unmarshal(data, &config); err == nil {
			return config, nil
		}
		return nil, fmt.Errorf("unsupported or invalid config format")
	}
}

func toProto(findings []rules.Finding) []*pb.Finding {
	result := make([]*pb.Finding, 0, len(findings))
	for _, f := range findings {
		result = append(result, &pb.Finding{
			Severity:       toProtoSeverity(f.Severity),
			Path:           f.Path,
			Message:        f.Message,
			Recommendation: f.Recommendation,
		})
	}
	return result
}

func toProtoSeverity(d rules.Danger) pb.Severity {
	switch d {
	case rules.DangerHigh:
		return pb.Severity_SEVERITY_HIGH
	case rules.DangerMedium:
		return pb.Severity_SEVERITY_MEDIUM
	case rules.DangerLow:
		return pb.Severity_SEVERITY_LOW
	}
	return pb.Severity_SEVERITY_UNSPECIFIED
}
