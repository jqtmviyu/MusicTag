package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"go.senan.xyz/taglib"
)

func main() {
	// 创建一个临时的最小 MP3 文件（只有 ID3v2 头 + 一帧静音）
	tmpDir := os.TempDir()
	mp3Path := filepath.Join(tmpDir, "test_taglib.mp3")

	// 写入一个极简的 MP3：ID3v2.3 头 + 少量音频数据
	// ID3v2 header: "ID3" + version 2.3 + flags + size
	data := []byte{
		'I', 'D', '3', // 标识
		0x03, 0x00, // 版本 2.3.0
		0x00, // flags
		0x00, 0x00, 0x00, 0x0a, // size = 10 bytes (synchsafe)
		// 10 bytes of padding (zeros)
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		// 一个最小的 MP3 帧（帧头 4 字节 + 少量数据）
		0xFF, 0xFB, 0x90, 0x00, // MPEG1 Layer3, 128kbps, 44100Hz, stereo
	}
	// 补充一些零作为音频数据
	for i := 0; i < 100; i++ {
		data = append(data, 0x00)
	}

	if err := os.WriteFile(mp3Path, data, 0644); err != nil {
		log.Fatalf("写入测试文件失败: %v", err)
	}
	defer os.Remove(mp3Path)

	fmt.Printf("测试文件: %s\n", mp3Path)

	// 测试写入标签
	fmt.Println("写入标签...")
	err := taglib.WriteTags(mp3Path, map[string][]string{
		taglib.Title:       {"测试标题"},
		taglib.Artist:      {"测试艺术家"},
		taglib.Album:       {"测试专辑"},
		taglib.AlbumArtist: {"测试专辑艺术家"},
		taglib.TrackNumber: {"1"},
		taglib.Date:        {"2026"},
		taglib.Genre:       {"Pop"},
	}, 0)
	if err != nil {
		log.Fatalf("写入标签失败: %v", err)
	}
	fmt.Println("写入标签成功 ✓")

	// 测试读取标签
	fmt.Println("读取标签...")
	tags, err := taglib.ReadTags(mp3Path)
	if err != nil {
		log.Fatalf("读取标签失败: %v", err)
	}
	fmt.Println("读取标签成功 ✓")
	fmt.Println("--- 标签内容 ---")
	for k, v := range tags {
		fmt.Printf("  %s: %v\n", k, v)
	}

	// 测试读取音频属性
	fmt.Println("\n读取音频属性...")
	props, err := taglib.ReadProperties(mp3Path)
	if err != nil {
		log.Fatalf("读取属性失败: %v", err)
	}
	fmt.Println("读取属性成功 ✓")
	fmt.Printf("  时长: %v\n", props.Length)
	fmt.Printf("  比特率: %d\n", props.BitRate)
	fmt.Printf("  采样率: %d\n", props.SampleRate)
	fmt.Printf("  声道数: %d\n", props.Channels)
	fmt.Printf("  格式: %s\n", props.Format)

	fmt.Println("\n全部测试通过！go-taglib 在 macOS x86 上工作正常。")
}
