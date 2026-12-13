import asyncio, sys
DROP_TYPE = int(sys.argv[1]) if len(sys.argv) > 1 else 7
DROP_DIR = sys.argv[2] if len(sys.argv) > 2 else 'b2c'
LOG = open('/tmp/mqtt_proxy.log','a', buffering=1)

async def read_packet(reader):
    first = await reader.readexactly(1)
    header = first
    mult, value = 1, 0
    while True:
        b = (await reader.readexactly(1))[0]
        header += bytes([b])
        value += (b & 127) * mult
        if not b & 128: break
        mult *= 128
    body = await reader.readexactly(value)
    return header + body, first[0] >> 4

async def pipe(src, dst, direction):
    try:
        while True:
            data, typ = await read_packet(src)
            drop = (direction == DROP_DIR and typ == DROP_TYPE)
            LOG.write(f'{direction} type={typ} len={len(data)} drop={drop}\n')
            if not drop:
                dst.write(data); await dst.drain()
    except (asyncio.IncompleteReadError, ConnectionResetError):
        pass
    finally:
        try: dst.close()
        except Exception: pass

async def handle(client, writer):
    broker_r, broker_w = await asyncio.open_connection('127.0.0.1', 1883)
    await asyncio.gather(pipe(client, broker_w, 'c2b'), pipe(broker_r, writer, 'b2c'))

async def main():
    server = await asyncio.start_server(handle, '127.0.0.1', 1884)
    async with server: await server.serve_forever()
asyncio.run(main())
