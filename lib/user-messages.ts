const USER_ERRORS: Record<string, string> = {
  invalid_request: "Não foi possível ler o pedido. Confira os campos e tente de novo.",
  unauthorized: "Entre na sua conta para continuar.",
  nao_autenticado: "Entre na sua conta para continuar.",
  senha_invalida: "A senha precisa ter entre 8 e 128 caracteres.",
  rate_limited: "Muitas tentativas. Espere um pouco e tente de novo.",
  limite_ip_cadastro: "Muitas contas criadas a partir desta rede hoje. Tente amanhã.",
  limite_excedido: "Muitas tentativas nesta hora. Tente de novo mais tarde.",
  cota_diaria_excedida: "A cota diária de envios acabou. Ela volta no próximo dia (UTC).",
  nome_em_uso: "Esse nome já pertence a outra pessoa.",
  nome_invalido: "O nome do app precisa ter entre 3 e 80 caracteres.",
  descricao_invalida: "A descrição precisa ter entre 10 e 4000 caracteres.",
  categoria_invalida: "A categoria precisa ter de 2 a 32 caracteres: letras minúsculas, números, _ ou -.",
  titulo_invalido: "O título precisa ter entre 3 e 120 caracteres.",
  slug_invalido: "Esse nome não gera um identificador válido.",
  plataforma_inalteravel: "A plataforma do app não pode mudar depois da primeira versão.",
  icone_invalido: "O ícone enviado não é aceito.",
  sha256_divergente: "O SHA-256 do arquivo não confere com o que o servidor calculou.",
  sha256_invalido: "Informe o SHA-256 com 64 caracteres hexadecimais.",
  formato_invalido: "Esse formato de arquivo não é aceito.",
  tamanho_invalido: "O arquivo passa do limite de tamanho.",
  url_externa_invalida: "O download do Windows precisa ser um link https público.",
  url_externa_obrigatoria: "Informe o link de download para Windows.",
  versao_nao_maior: "A versão nova precisa ser maior que a atual.",
  versao_invalida: "Use uma versão no formato 1.2.3.",
  conta_bloqueada: "Esta conta está bloqueada.",
  app_retirado: "Este app foi retirado e o nome continua reservado.",
  ja_publico: "Essa versão já está na loja pública.",
  solicitacao_nao_encontrada: "Não encontramos essa solicitação.",
  status_invalido: "Essa mudança de status não é aceita.",
  versao_publicacao_invalida: "Informe a versão publicada no formato certo.",
};

export function explainUserError(
  code: string | null | undefined,
  fallback = "Não foi possível concluir. Tente de novo.",
): string {
  const raw = (code ?? "").trim();
  if (!raw) return fallback;
  const known = USER_ERRORS[raw];
  if (known) return known;
  if (raw.includes(" ")) return raw;
  return fallback;
}

export function orderStatusLabel(status: string): string {
  const labels: Record<string, string> = {
    pending: "aguardando pagamento",
    paid: "pago",
    failed: "não aprovado",
    refunded: "reembolsado",
  };
  return labels[status] ?? status;
}

export function auditActionLabel(action: string): string {
  const labels: Record<string, string> = {
    "auth.login": "entrada na conta",
    "auth.register": "cadastro",
    "desktop.login": "entrada no aplicativo",
    "desktop.logout": "saída do aplicativo",
    "pairing.confirm": "computador pareado",
    "pairing.confirm_email": "pareamento por e-mail",
    "pairing.revoke": "computador desconectado",
    "release.upload": "arquivo publicado",
    "release.rollback": "versão anterior restaurada",
    "store.approve": "app aprovado na loja",
    "store.reject": "app recusado na loja",
    "store.unpublish": "app retirado da loja",
    "store.verify": "app verificado",
    "store.restore": "app restaurado",
    "store.ban": "conta bloqueada na loja",
    "admin.user.update": "conta alterada por um administrador",
  };
  return labels[action] ?? action;
}
