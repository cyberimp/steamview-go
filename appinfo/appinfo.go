package appinfo

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
)

const magicV2A uint32 = 0x0756442a

type shardHeader struct {
	Magic           uint32
	Universe        uint32
	ShardIndex      uint32
	ShardCount      uint32
	AppCount        uint32
	IndexSize       uint32
	StringCount     uint32
	StringTableSize uint32
	DataSize        uint32
	IndexCRC        uint32
	HeaderCRC       uint32
}

type indexEntry struct {
	AppID       uint32
	DataOffset  uint32
	DataSize    uint32
	SummarySize uint32
}

const (
	typeArray byte = iota
	typeString
	typeUint32
	typeFloat
	typePtr
	typeWstring
	typeColor
	typeUint64
	typeEndArray
	typeInt64 = 10
)

type Node struct {
	Name  string
	Value string
	Array []*Node
}

type AppInfo struct {
	AppID uint32
	Root  *Node
}

var (
	collection    []AppInfo
	Reading       = true
	maxProgress   int64
	progress      int64
	progressMutex sync.Mutex
)

func GetProgress() float32 {
	progressMutex.Lock()
	defer progressMutex.Unlock()
	if maxProgress == 0 {
		return 0
	}
	return float32(progress) / float32(maxProgress)
}

func addProgress(delta int64) {
	progressMutex.Lock()
	defer progressMutex.Unlock()
	progress += delta
}

func (n *Node) String() string {
	if n == nil {
		return ""
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%q: ", n.Name))
	if n.Array == nil {
		sb.WriteString(fmt.Sprintf("%q", n.Value))
	} else {
		sb.WriteString("{\n")
		for _, node := range n.Array {
			sb.WriteString(fmt.Sprintf("%s\n", node.String()))
		}
		sb.WriteString("}\n")
	}
	return sb.String()
}

func (n *Node) GetValue(path string) string {
	if n == nil {
		return ""
	}
	if path == n.Name {
		return n.Value
	}
	spPath := strings.Split(path, ":")
	if len(spPath) == 1 || n.Name != spPath[0] || n.Array == nil {
		return ""
	}

	for i := 0; i < len(n.Array); i++ {
		if n.Array[i].Name == spPath[1] {
			return n.Array[i].GetValue(strings.Join(spPath[1:], ":"))
		}
	}

	return ""
}

func (i *AppInfo) GetValue(path string) string {
	if i == nil || i.Root == nil {
		return ""
	}
	return i.Root.GetValue(path)
}

func (i *AppInfo) GetAlign() string {
	if Reading {
		return "CenterCenter"
	}
	return i.GetValue("appinfo:common:library_assets:logo_position:pinned_position")
}

func (i *AppInfo) GetWidth() string {
	if Reading {
		return fmt.Sprintf("%f", GetProgress())
	}
	return i.GetValue("appinfo:common:library_assets:logo_position:width_pct")
}

func (i *AppInfo) GetHeight() string {
	if Reading {
		return fmt.Sprintf("%f", GetProgress())
	}
	return i.GetValue("appinfo:common:library_assets:logo_position:height_pct")
}

func (i *AppInfo) GetName() string {
	if Reading {
		return "_VDF_READING"
	}
	return i.GetValue("appinfo:common:name")
}

func readUint32Val(r io.Reader) (uint32, error) {
	var v uint32
	err := binary.Read(r, binary.LittleEndian, &v)
	return v, err
}

func readUint32(r io.Reader) (string, error) {
	v, err := readUint32Val(r)
	return strconv.FormatUint(uint64(v), 10), err
}

func readInt64(r io.Reader) (string, error) {
	var v int64
	err := binary.Read(r, binary.LittleEndian, &v)
	return strconv.FormatInt(v, 10), err
}

func readUint64(r io.Reader) (string, error) {
	var v uint64
	err := binary.Read(r, binary.LittleEndian, &v)
	return strconv.FormatUint(v, 10), err
}

func readFloat32(r io.Reader) (string, error) {
	var v float32
	err := binary.Read(r, binary.LittleEndian, &v)
	return strconv.FormatFloat(float64(v), 'f', -1, 32), err
}

func readCString(r *bytes.Reader) (string, error) {
	var buf []byte
	for {
		b, err := r.ReadByte()
		if err != nil {
			return "", err
		}
		if b == 0 {
			return string(buf), nil
		}
		buf = append(buf, b)
	}
}

func readKeyName(r *bytes.Reader, stringTable []string) (string, error) {
	idx, err := readUint32Val(r)
	if err != nil {
		return "", err
	}
	if int(idx) >= len(stringTable) {
		return "", fmt.Errorf("string table index %d out of range (%d)", idx, len(stringTable))
	}
	return stringTable[idx], nil
}

func readNode(r *bytes.Reader, stringTable []string) (*Node, error) {
	nodeType, err := r.ReadByte()
	if err != nil {
		return nil, err
	}

	if nodeType == typeEndArray {
		return nil, nil
	}

	curNode := new(Node)
	curNode.Name, err = readKeyName(r, stringTable)
	if err != nil {
		return nil, err
	}

	switch nodeType {
	case typeArray:
		for {
			subNode, err := readNode(r, stringTable)
			if err != nil {
				return nil, err
			}
			if subNode == nil {
				break
			}
			curNode.Array = append(curNode.Array, subNode)
		}
	case typeString:
		curNode.Value, err = readCString(r)
	case typeUint32, typePtr, typeColor:
		curNode.Value, err = readUint32(r)
	case typeFloat:
		curNode.Value, err = readFloat32(r)
	case typeInt64:
		curNode.Value, err = readInt64(r)
	case typeUint64:
		curNode.Value, err = readUint64(r)
	case typeWstring:
		curNode.Value, err = readUint32(r)
	default:
		return nil, fmt.Errorf("unknown node type: %d", nodeType)
	}

	if err != nil {
		return nil, err
	}
	return curNode, nil
}

func GetAppInfo(appId uint32) AppInfo {
	if Reading {
		return AppInfo{}
	}

	num := sort.Search(len(collection), func(i int) bool {
		return collection[i].AppID >= appId
	})
	if num < len(collection) && collection[num].AppID == appId {
		return collection[num]
	}
	return AppInfo{}
}

func parseShardFile(filePath string) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		panic(err)
	}
	defer addProgress(int64(len(data)))

	if len(data) < 44 {
		panic(fmt.Sprintf("shard file too small: %s", filePath))
	}

	r := bytes.NewReader(data)
	var hdr shardHeader
	if err := binary.Read(r, binary.LittleEndian, &hdr); err != nil {
		panic(err)
	}
	if hdr.Magic != magicV2A {
		panic(fmt.Sprintf("unsupported magic in %s: 0x%x", filePath, hdr.Magic))
	}

	if hdr.AppCount == 0 {
		return
	}

	// 1. Читаем индексные записи (начинаются сразу после 44-байтного заголовка)
	entries := make([]indexEntry, hdr.AppCount)
	for i := uint32(0); i < hdr.AppCount; i++ {
		if err := binary.Read(r, binary.LittleEndian, &entries[i]); err != nil {
			panic(err)
		}
		// Пропускаем оставшиеся байты сводки (SummarySize)
		if _, err := r.Seek(int64(entries[i].SummarySize), io.SeekCurrent); err != nil {
			panic(err)
		}
	}

	// 2. Читаем таблицу строк (сразу после IndexSize)
	stringTableOffset := int64(44 + hdr.IndexSize)
	if _, err := r.Seek(stringTableOffset, io.SeekStart); err != nil {
		panic(err)
	}

	stringTable := make([]string, hdr.StringCount)
	for i := uint32(0); i < hdr.StringCount; i++ {
		s, err := readCString(r)
		if err != nil {
			panic(fmt.Sprintf("failed to read string %d in %s: %v", i, filePath, err))
		}
		stringTable[i] = s
	}

	// 3. Читаем VDF-дерево для каждой игры (начинаются после StringTableSize)
	dataSectionStart := stringTableOffset + int64(hdr.StringTableSize)
	for _, entry := range entries {
		// DataOffset указан от начала секции данных; первые 20 байт записи — Binary SHA-1
		entryStart := dataSectionStart + int64(entry.DataOffset) + 20
		if entryStart >= int64(len(data)) {
			panic(fmt.Sprintf("invalid data offset for app %d in %s", entry.AppID, filePath))
		}

		vdfReader := bytes.NewReader(data[entryStart:])
		root, err := readNode(vdfReader, stringTable)
		if err != nil {
			panic(fmt.Sprintf("failed to parse VDF for app %d in %s: %v", entry.AppID, filePath, err))
		}

		collection = append(collection, AppInfo{
			AppID: entry.AppID,
			Root:  root,
		})
	}
}

func ParseAsync(dirPath string) {
	files, err := filepath.Glob(filepath.Join(dirPath, "appinfo_*.vdf"))
	if err != nil {
		panic(err)
	}
	if len(files) == 0 {
		panic("no appinfo_*.vdf shard files found in: " + dirPath)
	}

	var totalSize int64
	for _, file := range files {
		if info, err := os.Stat(file); err == nil {
			totalSize += info.Size()
		}
	}
	maxProgress = totalSize

	for _, file := range files {
		parseShardFile(file)
	}

	sort.Slice(collection, func(i, j int) bool {
		return collection[i].AppID < collection[j].AppID
	})

	Reading = false
}
