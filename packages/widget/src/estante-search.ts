import { LitElement, css, html } from "lit";
import { customElement, property, state } from "lit/decorators.js";

type Product = {
  id?: string;
  name?: string;
  sku?: string;
  priceCents?: string | number;
};

@customElement("estante-search")
export class EstanteSearch extends LitElement {
  @property({ attribute: "api-base" }) apiBase = "http://localhost:8080";
  @property({ attribute: "public-key" }) publicKey = "";
  @state() private query = "";
  @state() private products: Product[] = [];
  @state() private error = "";

  static styles = css`
    :host {
      display: block;
      font-family: ui-sans-serif, system-ui, sans-serif;
    }
    form {
      display: flex;
      gap: 0.5rem;
    }
    input {
      flex: 1;
      padding: 0.5rem;
    }
    li {
      margin-top: 0.5rem;
    }
  `;

  render() {
    return html`
      <form @submit=${this.onSubmit}>
        <input .value=${this.query} @input=${this.onInput} placeholder="商品を検索" />
        <button type="submit">検索</button>
      </form>
      ${this.error ? html`<p>${this.error}</p>` : null}
      <ul>
        ${this.products.map((p) => html`<li>${p.name} (${p.sku})</li>`)}
      </ul>
    `;
  }

  private onInput(event: Event) {
    this.query = (event.target as HTMLInputElement).value;
  }

  private async onSubmit(event: Event) {
    event.preventDefault();
    this.error = "";
    const url = new URL("/v1/search", this.apiBase);
    url.searchParams.set("query", this.query);
    const res = await fetch(url, { headers: { "X-Estante-Public-Key": this.publicKey } });
    if (!res.ok) {
      this.error = "検索できませんでした";
      return;
    }
    const body = (await res.json()) as { products?: Product[] };
    this.products = body.products ?? [];
  }
}

declare global {
  interface HTMLElementTagNameMap {
    "estante-search": EstanteSearch;
  }
}
