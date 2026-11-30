export function BuyUnavailable() {
  return (
    <div className="card mt-8 px-5 py-6" role="status">
      <p className="text-2xl font-semibold">Venda indisponível</p>
      <p className="mt-3 text-sm leading-relaxed text-muted">
        A compra não está aberta neste ambiente. A licença e o download só são
        liberados depois que o Mercado Pago confirma o pagamento. Se você já
        comprou, entre na sua conta para ver a licença.
      </p>
    </div>
  );
}
