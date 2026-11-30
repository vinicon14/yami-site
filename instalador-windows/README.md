# Instalador do YAMI OS para Windows

Programa gráfico que grava a ISO híbrida mais recente num pendrive e cria a partição de persistência. Fica isolado do app Next.js: o `npm` do site não compila esta pasta.

## O que ele faz

1. Abre sem pedir administrador. O manifesto do `.exe` pede `asInvoker`. Sem isso, o Windows trata um arquivo com "Instalador" no nome como setup e mostra o UAC na abertura.
2. Lê `https://yami-site-pi.vercel.app/api/yamios/latest` (ou `YAMIOS_MANIFEST_URL`).
3. Se `iso.urlUnica` for um https, baixa esse arquivo. Senão, baixa `iso.partes` em ordem e concatena.
4. Confere o sha256 de cada parte e o sha256 da ISO montada.
5. Por padrão mostra só pendrive e cartão (USB/SD/MMC com mídia removível). HD e SSD externos ficam atrás de "Mostrar discos externos (HD/SSD)", com aviso vermelho. O disco do sistema, o de boot e qualquer disco com volume do Windows ou pagefile nunca entram.
6. Ao escolher o disco, lista letras, rótulos e espaço usado que serão apagados. A confirmação pede a caixa, a palavra `APAGAR` e o tamanho, a letra ou o nome exibido. Pendrive só entra na lista padrão quando o Get-PhysicalDisk confirma USB, SD ou MMC, o MediaType do Win32 é Removable Media, o tamanho é de até 128 GiB e não há sinal de HDD/SSD. Sem essa confirmação, o disco fica na opção de externos. NVMe, SATA e os outros barramentos internos não aparecem nem nessa opção.
7. O `.exe` elevado (`--gravar`) não acredita num bit do arquivo de pedido. Se o disco exige confirmação extra, ele mesmo mostra a contagem de 5 segundos e a frase, e só então grava. Sem número de série, só aceita pendrive de até 128 GiB e a assinatura GPT ou MBR tem de ser lida de novo e bater.
8. Acrescenta a partição livre depois da ISO (a 3ª quando a ISO tem as duas de sempre), sem alterar a EFI nem o código de boot do MBR, e formata essa partição.

No fim: "Pronto! Reinicie o computador e aperte F12 (ou a tecla de boot do seu PC) para iniciar o YAMI OS."

## Como o ext4 foi resolvido

O Windows não tem `mkfs.ext4`. O instalador **gera o sistema de arquivos em Go**, no pacote `internal/ext4`, em vez de embutir uma imagem pronta ou um binário do e2fsprogs.

A imagem segue o layout que o `mkfs.ext4` produz quando se desliga journal, metadata_csum, flex_bg e resize_inode: blocos de 4 KiB, inodes de 256 bytes, extents, rótulo `persistence` e o arquivo `/persistence.conf` com a linha `/ union`. Os testes rodam `e2fsck -fn` e `debugfs` em imagens de 16 MiB, 200 MiB e 400 MiB (vários grupos, inclusive grupo sem superbloco de backup).

A partição GPT/MBR ocupa todo o espaço livre depois da ISO, alinhada a 1 MiB, como o `sfdisk --append`. O sistema de arquivos usa essa partição inteira, arredondada para baixo em blocos de 4 KiB. Se o último grupo não couber a própria tabela (superbloco, descritores, bitmaps e inodes), esse resto fica fora do sistema de arquivos. Na prática são algumas dezenas de KiB, não o pendrive inteiro.

Limitações de propósito:

- Não há journal nem checksum de metadados. Tirar o pendrive no meio de uma escrita na persistência pode pedir `fsck`. A ISO gravada antes disso não depende do journal.
- Sem o recurso de 64 bits, o volume para em 16 TiB. Não é um caso de pendrive.
- O disco precisa de setor lógico de 512 bytes. Outro tamanho aborta antes de apagar.
- A página de confirmação do Google Drive para arquivo grande é tratada por tentativa (`confirm=`). Um link que não seja download direto pode falhar com uma mensagem, sem gravar.
- É preciso espaço temporário no Windows para a ISO (hoje cerca de 3,3 GB).

## Build

No Linux, sem CGO e sem compilador MinGW:

```sh
cd instalador-windows
go test ./...
sh build.sh
```

O `.exe` sai em `dist/YamiOS-Instalador.exe`. O GitHub Actions (`.github/workflows/instalador-windows.yml`) faz o mesmo num runner Ubuntu e, de novo, num runner Windows. Os dois publicam o arquivo como artefato. Não há serviço pago.

`sh build.sh` também confere que o binário contém `asInvoker`.

## Testes

`go test ./...` cobre o filtro de discos, o parse do manifesto, o sha256, o cálculo da partição (GPT híbrida e MBR) e o ext4. A janela Win32 e a escrita em `\\.\PhysicalDriveN` só compilam para `GOOS=windows`; não há como gravar um pendrive neste ambiente.
