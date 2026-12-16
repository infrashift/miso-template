// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package template

import (
	"errors"
	"fmt"
	"strings"

	dep "github.com/infrashift/miso-template/dependency"
	"github.com/infrashift/openmiso/api"
)

// ask gives the data of a query. It records that the template uses the query.
// Without data, it also records that the query needs its data, and found is false.
func ask[T any](i *funcMapInput, d dep.Dependency) (value T, found bool, err error) {
	i.used.Add(d)
	data, found := i.brain.Recall(d)
	if !found {
		i.missing.Add(d)
		return value, false, nil
	}
	if data == nil {
		return value, true, nil
	}
	value, ok := data.(T)
	if !ok {
		return value, true, fmt.Errorf("%s: the data has the incorrect type %T", d, data)
	}
	return value, true, nil
}

// askList gives the list of a query. Without data, the list is empty, not nil.
func askList[T any](i *funcMapInput, d dep.Dependency) ([]T, error) {
	list, _, err := ask[[]T](i, d)
	if list == nil {
		list = []T{}
	}
	return list, err
}

// askObject gives the object of a query. Without data, the result is nil without
// a type. Then a template can read a field of it without an error.
func askObject[T any](i *funcMapInput, d dep.Dependency) (any, error) {
	object, _, err := ask[*T](i, d)
	if object == nil {
		return nil, err
	}
	return object, err
}

// datacenters is the template function datacenters.
func (i *funcMapInput) datacenters(ignore ...bool) ([]string, error) {
	if len(ignore) > 1 {
		return nil, fmt.Errorf("datacenters: wrong number of arguments, expected 0 or 1, but got %d", len(ignore))
	}
	d, err := dep.NewCatalogDatacentersQuery(len(ignore) == 1 && ignore[0])
	if err != nil {
		return nil, err
	}
	return askList[string](i, d)
}

// partitions is the template function partitions.
func (i *funcMapInput) partitions() ([]*dep.Partition, error) {
	d, err := dep.NewListPartitionsQuery()
	if err != nil {
		return nil, err
	}
	return askList[*dep.Partition](i, d)
}

// file is the template function file.
func (i *funcMapInput) file(path string) (string, error) {
	if path == "" {
		return "", nil
	}
	sandbox, name, err := resolveInSandbox(i.sandboxPath, strings.TrimSpace(path))
	if err != nil {
		return "", err
	}
	d, err := dep.NewSandboxFileQuery(sandbox, name)
	if err != nil {
		return "", err
	}
	text, _, err := ask[string](i, d)
	return text, err
}

// key is the template function key.
func (i *funcMapInput) key(name string) (string, error) {
	if name == "" {
		return "", nil
	}
	d, err := dep.NewKVGetQuery(name)
	if err != nil {
		return "", err
	}
	d.EnableBlocking()
	text, _, err := ask[string](i, d)
	return text, err
}

// keyExists is the template function keyExists.
func (i *funcMapInput) keyExists(name string) (bool, error) {
	if name == "" {
		return false, nil
	}
	d, err := dep.NewKVGetQuery(name)
	if err != nil {
		return false, err
	}
	value, _, err := ask[any](i, d)
	return value != nil, err
}

// keyOrDefault is the template function keyOrDefault.
func (i *funcMapInput) keyOrDefault(name, def string) (string, error) {
	if name == "" {
		return def, nil
	}
	d, err := dep.NewKVGetQuery(name)
	if err != nil {
		return "", err
	}
	text, _, err := ask[string](i, d)
	if text == "" {
		return def, err
	}
	return text, err
}

// pairs gives the pairs below a prefix. With allLevels, it gives all the levels.
// Without it, it gives only the first level. It ignores the keys of the folders.
// With failEmpty, an empty result is the same as no data. Then the program
// does not render the template.
func (i *funcMapInput) pairs(prefix string, allLevels, failEmpty bool) ([]*dep.KeyPair, error) {
	result := []*dep.KeyPair{}
	if prefix == "" {
		return result, nil
	}
	d, err := dep.NewKVListQuery(prefix)
	if err != nil {
		return result, err
	}
	pairs, found, err := ask[[]*dep.KeyPair](i, d)
	if err != nil {
		return result, err
	}
	for _, pair := range pairs {
		folder := pair.Key == "" || strings.HasSuffix(pair.Key, "/")
		if !folder && (allLevels || !strings.Contains(pair.Key, "/")) {
			result = append(result, pair)
		}
	}
	if found && failEmpty && len(result) == 0 {
		i.missing.Add(d)
	}
	return result, nil
}

// ls is the template function ls.
func (i *funcMapInput) ls(prefix string) ([]*dep.KeyPair, error) {
	return i.pairs(prefix, false, false)
}

// safeLs is the template function safeLs.
func (i *funcMapInput) safeLs(prefix string) ([]*dep.KeyPair, error) {
	return i.pairs(prefix, false, true)
}

// tree is the template function tree.
func (i *funcMapInput) tree(prefix string) ([]*dep.KeyPair, error) {
	return i.pairs(prefix, true, false)
}

// safeTree is the template function safeTree.
func (i *funcMapInput) safeTree(prefix string) ([]*dep.KeyPair, error) {
	return i.pairs(prefix, true, true)
}

// node is the template function node.
func (i *funcMapInput) node(name ...string) (any, error) {
	d, err := dep.NewCatalogNodeQuery(strings.Join(name, ""))
	if err != nil {
		return nil, err
	}
	return askObject[dep.CatalogNode](i, d)
}

// nodes is the template function nodes.
func (i *funcMapInput) nodes(options ...string) ([]*dep.Node, error) {
	d, err := dep.NewCatalogNodesQuery(strings.Join(options, ""))
	if err != nil {
		return nil, err
	}
	return askList[*dep.Node](i, d)
}

// peerings is the template function peerings.
func (i *funcMapInput) peerings(options ...string) ([]*dep.Peering, error) {
	d, err := dep.NewListPeeringQuery(strings.Join(options, ""))
	if err != nil {
		return nil, err
	}
	return askList[*dep.Peering](i, d)
}

// service is the template function service.
func (i *funcMapInput) service(options ...string) ([]*dep.HealthService, error) {
	if len(options) == 0 || options[0] == "" {
		return []*dep.HealthService{}, nil
	}
	d, err := dep.NewHealthServiceQuery(strings.Join(options, "|"))
	if err != nil {
		return nil, err
	}
	return askList[*dep.HealthService](i, d)
}

// connect is the template function connect.
func (i *funcMapInput) connect(options ...string) ([]*dep.HealthService, error) {
	if len(options) == 0 || options[0] == "" {
		return []*dep.HealthService{}, nil
	}
	d, err := dep.NewHealthConnectQuery(strings.Join(options, "|"))
	if err != nil {
		return nil, err
	}
	return askList[*dep.HealthService](i, d)
}

// services is the template function services.
func (i *funcMapInput) services(options ...string) ([]*dep.CatalogSnippet, error) {
	d, err := dep.NewCatalogServicesQuery(strings.Join(options, ""))
	if err != nil {
		return nil, err
	}
	return askList[*dep.CatalogSnippet](i, d)
}

// caRoots is the template function caRoots.
func (i *funcMapInput) caRoots(...string) ([]*api.CARoot, error) {
	return askList[*api.CARoot](i, dep.NewConnectCAQuery())
}

// caLeaf is the template function caLeaf.
func (i *funcMapInput) caLeaf(service ...string) (result any, err error) {
	if len(service) == 0 || service[0] == "" {
		return result, nil
	}
	return askObject[api.LeafCert](i, dep.NewConnectLeafQuery(service[0]))
}

// pkiCert is the template function pkiCert.
func (i *funcMapInput) pkiCert(args ...string) (result any, err error) {
	if len(args) == 0 {
		return result, nil
	}
	data, err := parsePairs(args[1:])
	if err != nil {
		return nil, err
	}
	d, err := dep.NewOpenBaoPKIQuery(args[0], i.destination, data)
	if err != nil {
		return nil, err
	}
	result, _, err = ask[any](i, d)
	return result, err
}

// secret is the template function secret. With only a path, it reads the secret.
// With more arguments, it writes them to the path.
func (i *funcMapInput) secret(args ...string) (result any, err error) {
	if len(args) == 0 {
		return result, nil
	}
	if len(args) == 1 {
		read, readErr := dep.NewOpenBaoReadQuery(args[0])
		if readErr != nil {
			return nil, readErr
		}
		return askObject[dep.Secret](i, read)
	}
	data, err := parsePairs(args[1:])
	if err != nil {
		return nil, err
	}
	write, err := dep.NewOpenBaoWriteQuery(args[0], data)
	if err != nil {
		return nil, err
	}
	return askObject[dep.Secret](i, write)
}

// secrets is the template function secrets.
func (i *funcMapInput) secrets(path string) ([]string, error) {
	if path == "" {
		return []string{}, nil
	}
	d, err := dep.NewOpenBaoListQuery(path)
	if err != nil {
		return nil, err
	}
	return askList[string](i, d)
}

// errNotPair is the error for an argument without an equal sign. It does not
// contain the argument, because that can be a secret.
var errNotPair = errors.New("not a k=v pair") // semscope: allow(NASA-P10-06) a sentinel error

// parsePairs reads arguments in the form key=value. It ignores empty arguments.
func parsePairs(args []string) (map[string]any, error) {
	data := make(map[string]any, len(args))
	for n, arg := range args {
		if arg == "" {
			continue
		}
		key, value, ok := strings.Cut(arg, "=")
		if !ok {
			return nil, fmt.Errorf("argument %d: %w", n+2, errNotPair)
		}
		data[strings.TrimSpace(key)] = strings.TrimSpace(value)
	}
	return data, nil
}
