import React, { useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import "./style.css";

function App() {
  const [servedBy, setServedBy] = useState("");
  const [orders, setOrders] = useState([]);
  const [item, setItem] = useState("");
  const [quantity, setQuantity] = useState(1);
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);

  async function loadOrders() {
    const response = await fetch("/api/orders");
    if (!response.ok) throw new Error("Could not load orders.");
    setOrders(await response.json());
  }

  useEffect(() => {
    async function loadPage() {
      try {
        const [infoResponse] = await Promise.all([
          fetch("/api/info"),
          loadOrders(),
        ]);
        if (!infoResponse.ok) throw new Error("Could not load service information.");
        const info = await infoResponse.json();
        setServedBy(info.served_by);
      } catch (requestError) {
        setError(requestError.message);
      }
    }

    loadPage();
  }, []);

  async function handleSubmit(event) {
    event.preventDefault();
    setError("");
    setSubmitting(true);

    try {
      const response = await fetch("/api/orders", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ item, quantity: Number(quantity) }),
      });
      if (!response.ok) throw new Error("Could not create order.");
      const createdOrder = await response.json();
      setOrders((currentOrders) => [...currentOrders, createdOrder]);
      setItem("");
      setQuantity(1);
    } catch (requestError) {
      setError(requestError.message);
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <main className="page-shell">
      <header className="topbar">
        <a className="brand" href="/" aria-label="Lunchbox home">
          <span className="brand-mark" aria-hidden="true">L</span>
          <span>lunchbox</span>
        </a>
        <div className="service-pill">
          <span className="live-dot" />
          Currently served by: <strong>{servedBy || "connecting..."}</strong>
        </div>
      </header>

      <section className="intro">
        <p className="eyebrow">GOOD FOOD, GOOD MOOD</p>
        <h1>What sounds<br />good today?</h1>
        <p className="intro-copy">A little something delicious is just an order away.</p>
      </section>

      <section className="content-grid">
        <div className="card order-card">
          <div className="card-heading">
            <div>
              <p className="eyebrow">MAKE IT A MEAL</p>
              <h2>Place an order</h2>
            </div>
            <span className="heading-icon" aria-hidden="true">✳</span>
          </div>
          <form onSubmit={handleSubmit}>
            <label htmlFor="item">What would you like?</label>
            <input
              id="item"
              name="item"
              type="text"
              placeholder="e.g. veggie burger"
              value={item}
              onChange={(event) => setItem(event.target.value)}
              required
            />
            <label htmlFor="quantity">How many?</label>
            <input
              id="quantity"
              name="quantity"
              type="number"
              min="1"
              step="1"
              value={quantity}
              onChange={(event) => setQuantity(event.target.value)}
              required
            />
            <button type="submit" disabled={submitting}>
              {submitting ? "Placing order..." : "Place my order"}
              <span aria-hidden="true">↗</span>
            </button>
          </form>
          {error && <p className="error-message" role="alert">{error}</p>}
        </div>

        <div className="card orders-card">
          <div className="card-heading">
            <div>
              <p className="eyebrow">FRESH FROM THE KITCHEN</p>
              <h2>Recent orders <span className="order-count">{orders.length}</span></h2>
            </div>
            <span className="heading-icon bowl-icon" aria-hidden="true">◉</span>
          </div>
          {orders.length === 0 ? (
            <div className="empty-state">
              <span className="empty-icon" aria-hidden="true">♡</span>
              <p>No orders yet</p>
              <span>Your next favorite meal starts here.</span>
            </div>
          ) : (
            <ul className="order-list">
              {orders.map((order) => (
                <li className="order-row" key={order.id}>
                  <span className="food-icon" aria-hidden="true">🍽</span>
                  <span className="order-name">{order.item}</span>
                  <span className="order-quantity">× {order.quantity}</span>
                </li>
              ))}
            </ul>
          )}
        </div>
      </section>
      <footer>MADE FOR THE MOMENTS THAT MATTER <span>•</span> ONE BITE AT A TIME</footer>
    </main>
  );
}

createRoot(document.getElementById("root")).render(
  <React.StrictMode>
    <App />
  </React.StrictMode>,
);
