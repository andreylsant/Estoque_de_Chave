import { api } from "./api";
import type { Produto } from "../types/produto";

export async function buscarProdutos(): Promise<Produto[]> {
  const response = await api.get("/produtos");

  return response.data;
}
export async function buscarRelatorioEstoque(): Promise<Produto[]> {
  const response = await api.get("/relatorios/estoque");
  return response.data;
}
export async function movimentarEstoque(id: string, quantidade: number, tipo: "entrada" | "saida"): Promise<Produto> {
  const response = await api.patch(`/produtos/${id}/estoque`, { quantidade, tipo });
  return response.data;
}

export async function editarProduto(produto: Produto): Promise<Produto> {
  const response = await api.put(`/produtos/${produto.id}`, {
    marca: produto.marca,
    modelo: produto.modelo,
    quantidade: produto.quantidade,
  });
  return response.data;
}

export async function removerProduto(id: string): Promise<void> {
  await api.delete(`/produtos/${id}`);
}
