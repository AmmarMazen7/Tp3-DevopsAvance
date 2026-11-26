import asyncio
import os
import uuid

import httpx
from fastapi import FastAPI
from fastapi.responses import JSONResponse
from pydantic import BaseModel

PRICING_URL = os.getenv("PRICING_URL", "http://pricing-engine:8080")
INTERNAL_MS = float(os.getenv("INTERNAL_WORK_MS", "5"))  # simulated validation/consolidation work

app = FastAPI()
client = httpx.AsyncClient(
    base_url=PRICING_URL,
    timeout=10.0,
    limits=httpx.Limits(max_connections=500, max_keepalive_connections=200),
)


class Order(BaseModel):
    item: str
    qty: int = 1
    customer_id: str = "anonymous"


@app.post("/order")
async def create_order(order: Order):
    # 1) validate
    if order.qty < 1:
        return JSONResponse(status_code=422, content={"error": "qty must be >= 1"})
    await asyncio.sleep(INTERNAL_MS / 1000.0)
    # 2) call pricing-engine (HTTP, synchronous from the caller's point of view)
    try:
        resp = await client.get("/price", params={"item": order.item, "qty": order.qty})
    except httpx.HTTPError:
        return JSONResponse(status_code=504, content={"error": "pricing-engine unreachable or timeout"})
    if resp.status_code != 200:
        return JSONResponse(status_code=502, content={"error": "pricing-engine failure", "upstream_status": resp.status_code})
    data = resp.json()
    # 3) consolidate
    return {
        "order_id": str(uuid.uuid4()),
        "customer_id": order.customer_id,
        "item": order.item,
        "qty": order.qty,
        "total": data["price"],
    }