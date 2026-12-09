package investigation

import (
	"encoding/json"
	"net"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/YunusEmreAlps/geko/internal/telemetry"
)

// Recognized values are presentation classifications, not an identity registry.
// Unknown/custom systems fall back to generic client activity.
func classifyDependency(s Span) (DependencyKind, string, string) {
	if s.Kind != telemetry.KindClient && s.Kind != telemetry.KindProducer && s.Kind != telemetry.KindConsumer {
		return DependencyService, "", ""
	}
	type marker struct {
		kind           DependencyKind
		value          string
		present, valid bool
	}
	db, dp, dv := semanticAlias(s.Attributes, "db.system.name", "db.system")
	rpc, rp, rv := semanticAlias(s.Attributes, "rpc.system.name", "rpc.system")
	http, hp, hv := semanticAlias(s.Attributes, "http.request.method", "http.method")
	messaging, mp, mv := semanticAlias(s.Attributes, "messaging.system.name", "messaging.system")
	markers := []marker{{DependencyDatabase, db, dp, dv}, {DependencyRPC, rpc, rp, rv}, {DependencyHTTP, http, hp, hv}, {DependencyMessaging, messaging, mp, mv}}
	var chosen marker
	count := 0
	for _, m := range markers {
		if m.present {
			count++
			chosen = m
		}
	}
	if count > 1 {
		return DependencyClient, "Client activity", "ambiguous protocol markers"
	}
	if count == 0 || !chosen.valid {
		if s.Kind != telemetry.KindClient {
			return DependencyService, "", ""
		}
		return DependencyClient, "Client activity", "protocol unavailable or malformed"
	}
	if chosen.kind == DependencyMessaging {
		op, _, ok := semanticAlias(s.Attributes, "messaging.operation.type")
		compatible := op == "create" && s.Kind == telemetry.KindProducer || op == "send" && (s.Kind == telemetry.KindProducer || s.Kind == telemetry.KindClient) || (op == "receive" || op == "settle") && s.Kind == telemetry.KindClient || op == "process" && s.Kind == telemetry.KindConsumer
		if ok && compatible {
			switch chosen.value {
			case "kafka", "rabbitmq", "activemq", "amazon_sqs", "aws_sqs", "azure_servicebus", "gcp_pubsub", "nats", "pulsar", "rocketmq":
				return DependencyMessaging, chosen.value + " · " + op, "retained messaging system, operation type and compatible span kind"
			}
		}
		return DependencyClient, "Messaging activity", "messaging operation or span kind unavailable, unsupported or conflicting"
	}
	if s.Kind != telemetry.KindClient {
		return DependencyService, "", ""
	}
	switch chosen.kind {
	case DependencyDatabase:
		switch chosen.value {
		case "redis", "valkey", "memcached":
			return DependencyCache, strings.ToUpper(chosen.value[:1]) + chosen.value[1:], "retained database system and CLIENT kind"
		case "postgresql":
			return DependencyDatabase, "PostgreSQL", "retained database system and CLIENT kind"
		case "mysql", "mariadb", "sqlite", "mongodb", "mssql", "microsoft.sql_server", "oracle", "cassandra", "elasticsearch", "opensearch", "cockroachdb", "db2", "h2", "neo4j", "dynamodb":
			return DependencyDatabase, chosen.value, "retained database system and CLIENT kind"
		}
	case DependencyRPC:
		switch chosen.value {
		case "grpc", "connect_rpc", "jsonrpc", "dubbo", "apache_dubbo", "java_rmi", "dotnet_wcf", "onc_rpc":
			return DependencyRPC, "RPC · " + chosen.value, "retained RPC system and CLIENT kind"
		}
	case DependencyHTTP:
		switch strings.ToUpper(chosen.value) {
		case "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", "CONNECT", "TRACE", "_OTHER":
			return DependencyHTTP, "HTTP", "retained HTTP method and CLIENT kind"
		}
	}
	return DependencyClient, "Client activity", "unrecognized protocol value"
}

func semanticAlias(attrs telemetry.Attributes, keys ...string) (value string, present, valid bool) {
	valid = true
	for _, k := range keys {
		raw, ok := attrs[k]
		if !ok {
			continue
		}
		present = true
		text, ok := raw.(string)
		if !ok || text == "" || strings.TrimSpace(text) != text || len(text) > 64 {
			valid = false
			continue
		}
		text = strings.ToLower(text)
		if value != "" && text != value {
			valid = false
		}
		value = text
	}
	return
}

func dependencyTarget(attrs telemetry.Attributes, kind DependencyKind) string {
	// Positive keys only; no URL, SQL, payload or message IDs. These strings
	// already passed capture policy, but are still unverified display labels.
	if kind == DependencyMessaging {
		for _, key := range []string{"messaging.destination.template", "messaging.destination.name"} {
			if value, ok := attrs[key].(string); ok && validDependencyLabel(value) {
				return value
			}
		}
		return ""
	}
	address, _ := attrs["server.address"].(string)
	if !validDependencyLabel(address) || strings.ContainsAny(address, "/@?#:") && net.ParseIP(address) == nil {
		return ""
	}
	if port, exists := attrs["server.port"]; exists {
		var n int64
		switch v := port.(type) {
		case int64:
			n = v
		case int:
			n = int64(v)
		case json.Number:
			var err error
			n, err = v.Int64()
			if err != nil {
				return ""
			}
		default:
			return ""
		}
		if n < 1 || n > 65535 {
			return ""
		}
		return net.JoinHostPort(address, strconv.FormatInt(n, 10))
	}
	return address
}

func validDependencyLabel(s string) bool {
	return s != "" && len(s) <= 256 && utf8.ValidString(s) && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "[]") && !strings.Contains(strings.ToLower(s), "redacted") && !strings.ContainsFunc(s, func(r rune) bool { return unicode.IsControl(r) || unicode.IsSpace(r) || unicode.Is(unicode.Cf, r) })
}
