package plugin

import (
	"context"
	"strings"

	gormizeropts "github.com/alex-held/protoc-gen-gorm/gormizer"

	"github.com/bufbuild/protoplugin"
	"github.com/charmbracelet/log"
	"github.com/davecgh/go-spew/spew"
	"github.com/muesli/termenv"
	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/reflect/protoreflect"
)

const VERSION = "0.0.1"

type GormizeType struct {
	File    protoreflect.FileDescriptor
	Name    string
	Package string
}

type PluginContext struct {
	Version string

	plugin         *protogen.Plugin
	ormableTypes   map[string]*GormizeType
	messages       map[string]struct{}
	currentFile    string
	currentPackage string
}

func parseParameter(param string) map[string]string {
	paramMap := make(map[string]string)

	params := strings.Split(param, ",")
	for _, param := range params {
		if strings.Contains(param, "=") {
			kv := strings.Split(param, "=")
			paramMap[kv[0]] = kv[1]
			continue
		}
		paramMap[param] = ""
	}

	return paramMap
}

func (p *PluginContext) prepare(ctx context.Context, pluginEnv protoplugin.PluginEnv, request protoplugin.Request) {
	params := parseParameter(request.Parameter())

	if strings.EqualFold(params["engine"], "postgres") {
		//	builder.dbEngine = ENGINE_POSTGRES
	} else {
		//	builder.dbEngine = ENGINE_UNSET
	}

	if strings.EqualFold(params["enums"], "string") {
		//	builder.stringEnums = true
	}

	if _, ok := params["gateway"]; ok {
		//	builder.gateway = true
	}

	if _, ok := params["quiet"]; ok {
		//	builder.suppressWarn = true
	}
}

func Generate(ctx context.Context, env protoplugin.PluginEnv, w protoplugin.ResponseWriter, request protoplugin.Request) error {

	files, err := request.AllFiles()
	if err != nil {
		return err
	}

	gc := &GenerationContext{
		ctx:            ctx,
		FileMap:        make(map[string]*protogen.GeneratedFile),
		Types:          make(map[string]*GormizeType),
		Messages:       make(map[string]struct{}),
		currentFile:    "",
		currentPackage: "",
	}

	files.RangeFiles(func(descriptor protoreflect.FileDescriptor) bool {
		gc.EnsureFile(descriptor)
		gc.collectMessages(descriptor)

		return true
	})

	return nil
}

func isOrmable(message protoreflect.MessageDescriptor) bool {
	ext := message.Extensions().ByName(protoreflect.Name(gormizeropts.E_Opts.Name))

	if ext == nil {
		exts := map[string]any{}
		for i := 0; i < message.Extensions().Len(); i++ {
			exts[string(message.Extensions().Get(i).Name())] = nil
		}
		log.Debug("message has no extension of name",
			"msg", message.Name(),
			"search_ext", gormizeropts.E_Opts.Name,
			"extensions", exts,
		)
		return false
	}

	opt := ext.Message().Options()
	if opt == nil {
		log.Debug("couldnt get Message Options")
		return false
	}

	gormopt, ok := opt.(*gormizeropts.GormMessageOptions)
	if !ok || opt == nil {
		log.Debug("couldnt get GormMessageOptions",
			"type", opt.ProtoReflect().Type(),
			"name", opt.ProtoReflect().Descriptor().Name(),
		)
		return false
	}
	// m, ok := proto.GetExtension(options, gormizeropts.E_Opts).(*gormizeropts.GormMessageOptions)

	return gormopt.Gormize
}

func (gc *GenerationContext) collectMessages(descriptor protoreflect.FileDescriptor) {
	messages := descriptor.Messages()
	for i := 0; i < messages.Len(); i++ {
		message := messages.Get(i)

		log.Debug("collecting message",
			"name", message.Name(),
			"message", message,
			"extensions", message.Extensions(),
		)
		if message.IsMapEntry() { // TODO: what does this mean?
			continue
		}

		typename := message.Name()
		gc.Messages[string(typename)] = struct{}{}

		if isOrmable(message) {

			gormize := NewGormizeType(string(typename), string(descriptor.Package().Name()), descriptor)
			gc.Types[string(typename)] = gormize
		}
	}
}

func NewGormizeType(name, gopkg string, descriptor protoreflect.FileDescriptor) *GormizeType {
	return &GormizeType{
		File:    descriptor,
		Name:    name,
		Package: gopkg,
	}
}

type GenerationContext struct {
	ctx      context.Context
	FileMap  map[string]*protogen.GeneratedFile
	Types    map[string]*GormizeType
	Messages map[string]struct{}

	currentFile    string
	currentPackage string
}

func (gc *GenerationContext) EnsureFile(descriptor protoreflect.FileDescriptor) {
	name := descriptor.Name()

	descriptor.Options().ProtoReflect().Range(func(field protoreflect.FieldDescriptor, value protoreflect.Value) bool {
		if field.Name() == "go_package" {
			gc.currentPackage = value.String()
		}
		return true
	})

	g := &protogen.GeneratedFile{}
	if _, ok := gc.FileMap[string(name)]; !ok {
		gc.FileMap[string(name)] = g
	}

}

func (p *PluginContext) Handle(ctx context.Context, pluginEnv protoplugin.PluginEnv, responseWriter protoplugin.ResponseWriter, request protoplugin.Request) error {
	return Generate(ctx, pluginEnv, responseWriter, request)
}

func dumpJSON(obj any) {
	spew.Config.DisableCapacities = true
	spew.Config.DisablePointerMethods = true
	spew.Config.DisableMethods = true
	//	spew.Config.SpewKeys = false
	spew.Config.DisablePointerAddresses = true
	spew.Config.SpewKeys = true
	dump := spew.Config.Sdump(obj)
	// dump, _ := json.MarshalIndent(obj, "", "  ")
	println(dump)
}

func New() *PluginContext {
	log.SetLevel(log.DebugLevel)
	log.SetColorProfile(termenv.ANSI)

	p := &PluginContext{
		Version:      VERSION,
		messages:     map[string]struct{}{},
		ormableTypes: map[string]*GormizeType{},
	}
	return p
}
