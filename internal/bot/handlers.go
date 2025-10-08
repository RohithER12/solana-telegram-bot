package bot

import (
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Handler struct {
	BOT *tgbotapi.BotAPI
	// Svc          *services.WalletService
	AllowedUsers map[int64]bool
}

func (h *Handler) Start() {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 30
	updates := h.BOT.GetUpdatesChan(u)

	for upd := range updates {
		if upd.Message == nil {
			continue
		}
		if !h.isAllowed(upd.Message.From.ID) {
			h.reply(upd.Message.Chat.ID, "⛔️ You are not authorized.")
			continue
		}
		switch {
		case strings.HasPrefix(upd.Message.Text, "/start"):
			h.reply(upd.Message.Chat.ID, "Hi! Use /help to see commands.")
		case strings.HasPrefix(upd.Message.Text, "/help"):
			h.reply(upd.Message.Chat.ID, "/address <idx>\n/send <fromIdx> <to> <amountSOL>\n/balance <idx>  (todo)\n/airdrop <idx>   (devnet only)")
		case strings.HasPrefix(upd.Message.Text, "/address"):
			// h.cmdAddress(upd.Message.Chat.ID, upd.Message.Text)
		case strings.HasPrefix(upd.Message.Text, "/send"):
			// h.cmdSend(upd.Message.Chat.ID, upd.Message.Text)
		default:
			h.reply(upd.Message.Chat.ID, "Unknown command. Try /help")
		}
	}
}

func (h *Handler) isAllowed(uid int64) bool {
	if len(h.AllowedUsers) == 0 {
		return true
	} // if you want open access
	return h.AllowedUsers[uid]
}

func (h *Handler) reply(chatID int64, msg string) {
	h.BOT.Send(tgbotapi.NewMessage(chatID, msg))
}

// func (h *Handler) cmdAddress(chatID int64, line string) {
// 	parts := strings.Fields(line)
// 	if len(parts) != 2 {
// 		h.reply(chatID, "Usage: /address <index>")
// 		return
// 	}
// 	idx, err := strconv.Atoi(parts[1])
// 	if err != nil {
// 		h.reply(chatID, "Index must be a number")
// 		return
// 	}
// 	addr, err := h.Svc.Address(idx)
// 	if err != nil {
// 		h.reply(chatID, err.Error())
// 		return
// 	}
// 	h.reply(chatID, fmt.Sprintf("Wallet[%d]: `%s`", idx, addr))
// }

// func (h *Handler) cmdSend(chatID int64, line string) {
// 	parts := strings.Fields(line)
// 	if len(parts) != 4 {
// 		h.reply(chatID, "Usage: /send <fromIdx> <toAddress> <amountSOL>")
// 		return
// 	}
// 	fromIdx, err := strconv.Atoi(parts[1])
// 	if err != nil {
// 		h.reply(chatID, "fromIdx must be a number")
// 		return
// 	}
// 	to := parts[2]
// 	amt, err := strconv.ParseFloat(parts[3], 64)
// 	if err != nil {
// 		h.reply(chatID, "amount must be a number")
// 		return
// 	}
// 	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
// 	defer cancel()
// 	url, err := h.Svc.Transfer(ctx, fromIdx, to, amt)
// 	if err != nil {
// 		h.reply(chatID, "Transfer failed: "+err.Error())
// 		return
// 	}
// 	h.reply(chatID, "✅ Sent! Explorer: "+url)
// }
