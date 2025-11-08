🧭 Mental Model (How to Think About It)

Senders are responsible for closing the channel.
Receivers should never close a channel they didn’t create.

Once closed:

Receivers can continue consuming until buffer is empty.

After that, they get zero values with ok=false.

Forgetting to close leads to deadlocks.

Closing too early or sending after close leads to panics.

### Slices

slices are just a reference of arrays which are used to allocate memory
slices increases the capacity by double when cap-len == 0
