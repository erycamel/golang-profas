#!/bin/bash
# This is a comment
ip route show | grep default | awk '{print $3}'