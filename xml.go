package hotconfig

import (
	"context"

	"unger.software/go-fs"
)

// LoadXML loads XML configuration from a file into a value of type T.
//
// It is a load function itself, not a factory: pass LoadXML[T] as the load
// argument of NewLoader, LoadAndWatch or MustLoadAndWatch.
//
// Type Parameters:
//   - T: The configuration type to unmarshal from XML
//
// Example:
//
//	type Config struct {
//	    XMLName  xml.Name `xml:"config"`
//	    Database string   `xml:"database"`
//	    Port     int      `xml:"port"`
//	}
//
//	loader, err := hotconfig.LoadAndWatch(
//	    "config.xml",
//	    hotconfig.LoadXML[Config],
//	    nil, // save (write-back function used by Set and Mutate)
//	    nil, nil, nil,
//	)
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	config := loader.Get()
//	fmt.Printf("DB: %s, Port: %d\n", config.Database, config.Port)
func LoadXML[T any](file fs.File) (config T, err error) {
	err = file.ReadXML(context.Background(), &config)
	if err != nil {
		return *new(T), err
	}
	return config, nil
}

// SaveXML marshals a configuration value of type T to compact XML and writes
// it to the file, overwriting any existing content. Use SaveXMLIndent to
// configure indentation.
//
// It is the write counterpart to LoadXML and is designed to be passed as the
// save function to the constructor for use by Loader.Mutate and Loader.Set.
//
// Type Parameters:
//   - T: The configuration type to marshal to XML
//
// Example:
//
//	type Config struct {
//	    XMLName  xml.Name `xml:"config"`
//	    Database string   `xml:"database"`
//	    Port     int      `xml:"port"`
//	}
//
//	loader := hotconfig.MustLoadAndWatch(
//	    "config.xml",
//	    hotconfig.LoadXML[Config],
//	    hotconfig.SaveXML[Config],
//	    nil, nil, nil,
//	)
//	err := loader.Mutate(false, func(cfg Config) (Config, error) {
//	    cfg.Port = 9090
//	    return cfg, nil
//	})
func SaveXML[T any](file fs.File, config T) error {
	return file.WriteXML(context.Background(), config)
}

// SaveXMLIndent returns a save function that writes XML with the given indent.
//
// An empty indent puts every element on its own line without indentation.
// With any indent, LoadXML reads the added whitespace back as character data
// into ",chardata" and ",innerxml" fields, so the text of a ",chardata" field
// grows with every save and load cycle. Use SaveXML for compact XML.
// The returned function can be passed as the save argument to NewLoader,
// LoadAndWatch, or MustLoadAndWatch.
func SaveXMLIndent[T any](indent string) func(file fs.File, config T) error {
	return func(file fs.File, config T) error {
		return file.WriteXMLIndent(context.Background(), config, indent)
	}
}
