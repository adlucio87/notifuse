package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Notifuse/notifuse/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMessageHistoryRepository_FilterSent(t *testing.T) {
	ctx := context.Background()

	t.Run("matches the message and its recipient together", func(t *testing.T) {
		mockWorkspaceRepo, repo, mock, db, cleanup := setupMessageHistoryTest(t)
		defer cleanup()
		mockWorkspaceRepo.EXPECT().GetConnection(ctx, "ws").Return(db, nil)
		mock.ExpectQuery("SELECT id, COALESCE.* FROM message_history").
			WillReturnRows(sqlmock.NewRows([]string{"id", "smtp_message_id", "contact_email"}).
				AddRow("m1", "", "Ann@Example.com").
				AddRow("m2", "rfc-2@example.com", "bob@example.com"))

		byID := domain.SentEmail{MessageID: "m1", Recipient: "ann@example.com"}
		byMessageID := domain.SentEmail{MessageID: "rfc-2@example.com", Recipient: "BOB@example.com"}
		wrongRecipient := domain.SentEmail{MessageID: "m1", Recipient: "bob@example.com"}
		unknown := domain.SentEmail{MessageID: "m9", Recipient: "ann@example.com"}
		noMessage := domain.SentEmail{Recipient: "ann@example.com"}

		sent, err := repo.FilterSent(ctx, "ws", []domain.SentEmail{byID, byMessageID, wrongRecipient, unknown, noMessage})
		require.NoError(t, err)
		assert.Equal(t, map[domain.SentEmail]bool{byID: true, byMessageID: true}, sent)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("asks nothing when no event names a message", func(t *testing.T) {
		_, repo, _, _, cleanup := setupMessageHistoryTest(t)
		defer cleanup()
		sent, err := repo.FilterSent(ctx, "ws", []domain.SentEmail{{Recipient: "ann@example.com"}})
		require.NoError(t, err)
		assert.Empty(t, sent)
	})
}
