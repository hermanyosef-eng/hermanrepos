package models

// Metode pembayaran booking.
const (
	MethodQRIS = "qris"
	MethodVA   = "va"
	MethodCard = "card"
	// MethodBalance dibayar langsung dari saldo, tanpa payment gateway.
	MethodBalance = "balance"
)

// CardFee adalah biaya tambahan pembayaran kartu kredit, dari total tagihan. Tidak ikut dikembalikan saat batal.
const CardFee = Rate(200) // 2,00%
