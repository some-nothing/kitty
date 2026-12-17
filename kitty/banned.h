/*
 * Copyright (C) 2021 Kovid Goyal <kovid at kovidgoyal.net>
 *
 * Distributed under terms of the GPL3 license.
 */

#pragma once


#define BANNED(func) sorry_##func##_is_a_banned_function

#undef strcpy // Flawfinder: ignore, this bans the function
#define strcpy(x, y) BANNED(strcpy) // Flawfinder: ignore, this bans the function
#undef strcat // Flawfinder: ignore, this bans the function
#define strcat(x, y) BANNED(strcat) // Flawfinder: ignore, this bans the function
#undef strncpy
#define strncpy(x, y, n) BANNED(strncpy)
#undef strncat
#define strncat(x, y, n) BANNED(strncat)

#undef sprintf // Flawfinder: ignore, this bans the function
#undef vsprintf // Flawfinder: ignore, this bans the function
#ifdef HAVE_VARIADIC_MACROS
#define sprintf(...) BANNED(sprintf) // Flawfinder: ignore, this bans the function
#define vsprintf(...) BANNED(vsprintf) // Flawfinder: ignore, this bans the function
#else
#define sprintf(buf, fmt, arg) BANNED(sprintf) // Flawfinder: ignore, this bans the function
#define vsprintf(buf, fmt, arg) BANNED(vsprintf) // Flawfinder: ignore, this bans the function
#endif

#undef gmtime
#define gmtime(t) BANNED(gmtime)
#undef localtime
#define localtime(t) BANNED(localtime)
#undef ctime
#define ctime(t) BANNED(ctime)
#undef ctime_r
#define ctime_r(t, buf) BANNED(ctime_r)
#undef asctime
#define asctime(t) BANNED(asctime)
#undef asctime_r
#define asctime_r(t, buf) BANNED(asctime_r)
