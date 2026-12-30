package provider

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	backupv1 "github.com/openeverest/openeverest/api/v2/backup/v1"
	s3class "github.com/openeverest/openeverest/backupstorageclasses/v2/s3"
	"github.com/openeverest/openeverest/provider-runtime/v2/controller"

	"github.com/openeverest/provider-milvus/definition/backupclasses"
)

func TestShippedBackupClasses(t *testing.T) {
	t.Parallel()

	p := New()
	classes := p.ShippedBackupClasses()
	require.Len(t, classes, 1)
	class := classes[0]
	assert.Equal(t, backupClassName, class.Name)
	assert.Equal(t, p.Name(), class.Spec.ExecutorProvider())

	entry := class.Spec.FindBackupStorageClass(s3class.ClassName)
	require.NotNil(t, entry)
	assert.Equal(t, &backupv1.BackupStorageTLSSupport{
		CustomCA:           backupv1.TLSOptionNone,
		InsecureSkipVerify: backupv1.TLSOptionNone,
	}, entry.TLS)
	assert.Equal(t, controller.TLSSupport{}, backupclasses.TLSSupport(backupClassName, s3class.ClassName))
}
