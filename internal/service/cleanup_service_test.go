package service

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"
)

// fakeUploader 可控的对象存储替身,用来验证"删前查存在、删后确认已消失"的删除流程
type fakeUploader struct {
	objects         map[string]bool  // 当前存在的 object
	deleteErr       map[string]error // 指定 key 删除时报错
	keepAfterDelete map[string]bool  // 指定 key:删除返回成功但对象还在(模拟假成功)
	deleteCalls     []string
}

func newFakeUploader(keys ...string) *fakeUploader {
	f := &fakeUploader{
		objects:         map[string]bool{},
		deleteErr:       map[string]error{},
		keepAfterDelete: map[string]bool{},
	}
	for _, key := range keys {
		f.objects[key] = true
	}
	return f
}

func (f *fakeUploader) Upload(ctx context.Context, objectKey string, reader io.Reader, size int64, contentType string) (string, error) {
	return "", errors.New("测试不涉及上传")
}

func (f *fakeUploader) Delete(ctx context.Context, objectKey string) error {
	f.deleteCalls = append(f.deleteCalls, objectKey)
	if err, ok := f.deleteErr[objectKey]; ok {
		return err
	}
	if f.keepAfterDelete[objectKey] {
		return nil // 假装删成功了,其实对象还在
	}
	delete(f.objects, objectKey)
	return nil
}

func (f *fakeUploader) Exists(ctx context.Context, objectKey string) (bool, error) {
	return f.objects[objectKey], nil
}

func (f *fakeUploader) PresignGet(ctx context.Context, objectKey string, expires time.Duration, forceDownload bool) (string, error) {
	return "", errors.New("测试不涉及签名")
}

func (f *fakeUploader) ObjectKey(relativePath string) string { return relativePath }

func (f *fakeUploader) StripPrefix(fullKey string) string { return fullKey }

func (f *fakeUploader) PublicURL(objectKey string) string { return objectKey }

// useFakeUploader 注入替身,测试结束后还原
func useFakeUploader(t *testing.T, fake *fakeUploader) {
	t.Helper()
	old := Uploader()
	SetUploader(fake)
	t.Cleanup(func() { SetUploader(old) })
}

// TestDeletePackageObject_Deleted 文件存在且删除后确实消失 → 记为已删除
func TestDeletePackageObject_Deleted(t *testing.T) {
	fake := newFakeUploader("code_packages/a.zip")
	useFakeUploader(t, fake)

	deleted, missing, err := deletePackageObject(context.Background(), "code_packages/a.zip")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !deleted {
		t.Fatalf("expected deleted=true")
	}
	if missing {
		t.Fatalf("expected missing=false")
	}
	if len(fake.deleteCalls) != 1 {
		t.Fatalf("expected 1 次删除请求, got %d", len(fake.deleteCalls))
	}
}

// TestDeletePackageObject_NotFound 桶里本来就没这个文件 → 记为"已不存在",不算删除失败
func TestDeletePackageObject_NotFound(t *testing.T) {
	fake := newFakeUploader()
	useFakeUploader(t, fake)

	deleted, missing, err := deletePackageObject(context.Background(), "code_packages/gone.zip")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if deleted {
		t.Fatalf("expected deleted=false")
	}
	if !missing {
		t.Fatalf("expected missing=true")
	}
	if len(fake.deleteCalls) != 0 {
		t.Fatalf("文件本来就不在,不该发起删除请求, got %d 次", len(fake.deleteCalls))
	}
}

// TestDeletePackageObject_DeleteError 删除报错 → 报错(上层保留 DB 行)
func TestDeletePackageObject_DeleteError(t *testing.T) {
	fake := newFakeUploader("code_packages/b.zip")
	fake.deleteErr["code_packages/b.zip"] = errors.New("storage down")
	useFakeUploader(t, fake)

	deleted, missing, err := deletePackageObject(context.Background(), "code_packages/b.zip")
	if err == nil {
		t.Fatalf("expected error")
	}
	if deleted || missing {
		t.Fatalf("expected deleted=false missing=false")
	}
}

// TestDeletePackageObject_StillExistsAfterDelete 删除"报成功"但对象还在 → 判失败
//
// 这是本次修复的核心:S3/COS 删不存在的 key 也返回成功,
// 不做删后校验就会"接口报告删除成功、线上文件还在"
func TestDeletePackageObject_StillExistsAfterDelete(t *testing.T) {
	fake := newFakeUploader("code_packages/c.zip")
	fake.keepAfterDelete["code_packages/c.zip"] = true
	useFakeUploader(t, fake)

	deleted, missing, err := deletePackageObject(context.Background(), "code_packages/c.zip")
	if err == nil {
		t.Fatalf("expected error(删后对象仍存在)")
	}
	if deleted || missing {
		t.Fatalf("expected deleted=false missing=false")
	}
}

// TestDeletePackageObject_UploaderNil 未配置对象存储 → 报错
func TestDeletePackageObject_UploaderNil(t *testing.T) {
	old := Uploader()
	SetUploader(nil)
	t.Cleanup(func() { SetUploader(old) })

	deleted, missing, err := deletePackageObject(context.Background(), "code_packages/d.zip")
	if err == nil {
		t.Fatalf("expected error")
	}
	if deleted || missing {
		t.Fatalf("expected deleted=false missing=false")
	}
}
