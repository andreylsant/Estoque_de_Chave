import { useEffect, useMemo, useState } from "react";
import { Link } from "react-router-dom";
import { ProductTable } from "../componets/ProductTable";
import { StockModal } from "../componets/StockModal";
import { ProductModal } from "../componets/ProductModal";
import { ConfirmModal } from "../componets/ConfirmModal";
import { buscarProdutos, editarProduto, movimentarEstoque, removerProduto } from "../services/produtoService";
import type { Produto } from "../types/produto";

export function Estoque() {
  const [produtos, setProdutos] = useState<Produto[]>([]);
  const [filtro, setFiltro] = useState("");
  const [ordem, setOrdem] = useState<"maior" | "menor">("menor");
  const [somenteBaixo, setSomenteBaixo] = useState(false);

  const [modalAberto, setModalAberto] = useState(false);
  const [produtoSelecionado, setProdutoSelecionado] =
    useState<Produto | null>(null);

  const [tipoMovimento, setTipoMovimento] =
    useState<"entrada" | "saida">("entrada");
  const [produtoEditando, setProdutoEditando] = useState<Produto | null>(null);
  const [produtoRemovendo, setProdutoRemovendo] = useState<Produto | null>(null);
  const [erroMovimento, setErroMovimento] = useState("");
  const usuarioLocal = (() => {
    try {
      const usuario = localStorage.getItem("usuario");
      return usuario ? JSON.parse(usuario) as { papel?: string } : null;
    } catch {
      return null;
    }
  })();
  const podeGerenciar = usuarioLocal?.papel === "administrador";

  useEffect(() => {
    buscarProdutos()
      .then(setProdutos)
      .catch((error) => {
        console.error("Erro ao buscar produtos:", error);
      });
  }, []);

  const produtosFiltrados = useMemo(() => {
    let resultado = [...produtos];

    if (filtro) {
      resultado = resultado.filter((produto) =>
        `${produto.marca} ${produto.modelo}`
          .toLowerCase()
          .includes(filtro.toLowerCase())
      );
    }

    if (somenteBaixo) {
      resultado = resultado.filter(
        (produto) => produto.quantidade <= 200
      );
    }

    resultado.sort((a, b) => {
      if (ordem === "maior") {
        return b.quantidade - a.quantidade;
      }

      return a.quantidade - b.quantidade;
    });

    return resultado;
  }, [produtos, filtro, ordem, somenteBaixo]);

  function abrirModal(
    produto: Produto,
    tipo: "entrada" | "saida"
  ) {
    setProdutoSelecionado(produto);
    setTipoMovimento(tipo);
    setModalAberto(true);
  }

  async function confirmarMovimento(quantidade: number) {
    if (!produtoSelecionado) {
      return;
    }

    try {
      const atualizado = await movimentarEstoque(produtoSelecionado.id, quantidade, tipoMovimento);
      setProdutos((produtosAtuais) =>
        produtosAtuais.map((produto) => produto.id === atualizado.id ? atualizado : produto)
      );
      setModalAberto(false);
      setProdutoSelecionado(null);
      setErroMovimento("");
    } catch (error) {
      console.error("Erro ao movimentar estoque:", error);
      setErroMovimento("Não foi possível atualizar o estoque no servidor.");
    }
  }

  async function confirmarEdicao(produto: Produto) {
    try {
      const atualizado = await editarProduto(produto);
      setProdutos((atuais) => atuais.map((item) => item.id === atualizado.id ? atualizado : item));
      setProdutoEditando(null);
    } catch (error) {
      console.error("Erro ao editar produto:", error);
    }
  }

  async function confirmarRemocao() {
    if (!produtoRemovendo) return;
    try {
      await removerProduto(produtoRemovendo.id);
      setProdutos((atuais) => atuais.filter((produto) => produto.id !== produtoRemovendo.id));
      setProdutoRemovendo(null);
    } catch (error) {
      console.error("Erro ao remover produto:", error);
    }
  }

  function fecharModal() {
    setModalAberto(false);
    setProdutoSelecionado(null);
  }

  return (
    <div>
      <div className="page-title">
        <div>
          <h2>Estoque</h2>
          <p>Consulte e gerencie suas chaves.</p>
        </div>
        {podeGerenciar && (
          <div className="page-actions">
            <Link className="button-primary" to="/produtos/novo">
              ＋ Cadastrar nova chave
            </Link>
          </div>
        )}
      </div>

      <div className="filters">
        <input
          type="text"
          placeholder="Buscar marca ou modelo..."
          value={filtro}
          onChange={(event) =>
            setFiltro(event.target.value)
          }
        />

        <select
          value={ordem}
          onChange={(event) =>
            setOrdem(
              event.target.value as "maior" | "menor"
            )
          }
        >
          <option value="menor">
            Menor estoque primeiro
          </option>

          <option value="maior">
            Maior estoque primeiro
          </option>
        </select>

        <label className="checkbox">
          <input
            type="checkbox"
            checked={somenteBaixo}
            onChange={(event) =>
              setSomenteBaixo(event.target.checked)
            }
          />

          Estoque abaixo de 200
        </label>
      </div>

      <ProductTable
        produtos={produtosFiltrados}
        onAdd={(produto) =>
          abrirModal(produto, "entrada")
        }
        onRemove={(produto) =>
          abrirModal(produto, "saida")
        }
        onEdit={setProdutoEditando}
        onDelete={setProdutoRemovendo}
        canManage={podeGerenciar}
      />

      {erroMovimento && <div className="message error">{erroMovimento}</div>}

      {modalAberto && produtoSelecionado && (
        <StockModal
          produto={produtoSelecionado}
          tipo={tipoMovimento}
          onConfirm={confirmarMovimento}
          onClose={fecharModal}
        />
      )}

      {produtoEditando && (
        <ProductModal
          produto={produtoEditando}
          onConfirm={confirmarEdicao}
          onClose={() => setProdutoEditando(null)}
        />
      )}

      {produtoRemovendo && (
        <ConfirmModal
          produto={produtoRemovendo}
          onConfirm={confirmarRemocao}
          onClose={() => setProdutoRemovendo(null)}
        />
      )}
    </div>
  );
}