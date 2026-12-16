import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { ProductModal } from './ProductModal';

describe('ProductModal', () => {
  it('rejects a negative quantity', () => {
    const onConfirm = vi.fn();
    render(
      <ProductModal
        produto={{ id: '1', marca: 'MGM', modelo: '1080', quantidade: 10 }}
        onConfirm={onConfirm}
        onClose={vi.fn()}
      />,
    );

    fireEvent.change(screen.getByLabelText('Quantidade'), { target: { value: '-1' } });
    fireEvent.click(screen.getByRole('button', { name: 'Salvar' }));

    expect(screen.getByText('Digite uma quantidade válida.')).toBeInTheDocument();
    expect(onConfirm).not.toHaveBeenCalled();
  });
});
