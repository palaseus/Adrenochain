/* SPDX-License-Identifier: MIT */
#include <stdint.h>
#include <stdio.h>

#include "mldsa_native.h"

/* stdin carries one length-prefixed context and fixed-size ML-DSA-65 inputs.
 * Exit 0 accepts, 1 rejects the signature and 2 rejects the input framing. */
int main(void)
{
    uint8_t public_key[MLDSA65_PUBLICKEYBYTES];
    uint8_t signature[MLDSA65_BYTES];
    uint8_t message[32];
    uint8_t context[255];
    int length = getchar();

    if (length == EOF ||
        fread(context, 1, (size_t)length, stdin) != (size_t)length ||
        fread(public_key, 1, sizeof(public_key), stdin) != sizeof(public_key) ||
        fread(signature, 1, sizeof(signature), stdin) != sizeof(signature) ||
        fread(message, 1, sizeof(message), stdin) != sizeof(message) ||
        getchar() != EOF || ferror(stdin))
        return 2;

    return mldsa_verify(signature, message, sizeof(message),
                                     context, (size_t)length, public_key) == 0 ? 0 : 1;
}
